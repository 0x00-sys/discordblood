#include <dave/dave.h>
#include <inttypes.h>
#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct Peer {
    uint64_t id;
    DAVEDecryptorHandle receiver;
    struct Peer *next;
} Peer;

typedef struct {
    DAVESessionHandle group;
    DAVEEncryptorHandle sender;
    DAVEKeyRatchetHandle pending;
    Peer *peers;
    uint64_t channel;
    char self[21];
    uint32_t ssrc;
    uint16_t transition;
    bool failed, changed, prepared, active;
    uint8_t *reply;
    size_t length;
} Session;

static void failure(const char *source, const char *reason, void *data) {
    (void)source;
    (void)reason;
    ((Session *)data)->failed = true;
}

static void clear_reply(Session *s) {
    if (s->reply) daveFree(s->reply);
    s->reply = NULL;
    s->length = 0;
}

static void discard_pending(Session *s) {
    if (s->pending) daveKeyRatchetDestroy(s->pending);
    s->pending = NULL;
    s->prepared = false;
}

void db_destroy(Session *s) {
    clear_reply(s);
    discard_pending(s);
    while (s->peers) {
        Peer *p = s->peers;
        s->peers = p->next;
        daveDecryptorDestroy(p->receiver);
        free(p);
    }
    if (s->sender) daveEncryptorDestroy(s->sender);
    if (s->group) daveSessionDestroy(s->group);
    free(s);
}

static void quiet(DAVELoggingSeverity severity, const char *file, int line, const char *message) {
    (void)severity;
    (void)file;
    (void)line;
    (void)message;
}

static void silence_logs(void) {
    // The default sink prints entire MLS payloads.
    daveSetLogSinkCallback(quiet);
}

Session *db_create(uint64_t self, uint64_t channel) {
    static pthread_once_t once = PTHREAD_ONCE_INIT;
    if (!self || !channel || pthread_once(&once, silence_logs)) return NULL;
    Session *s = calloc(1, sizeof *s);
    if (!s) return NULL;
    s->channel = channel;
    snprintf(s->self, sizeof s->self, "%" PRIu64, self);
    s->group = daveSessionCreate(NULL, "", failure, s);
    s->sender = daveEncryptorCreate();
    if (!s->group || !s->sender || s->failed) {
        db_destroy(s);
        return NULL;
    }
    return s;
}

bool db_peer(Session *s, uint64_t id, bool add) {
    if (!id) return false;
    char user[21];
    snprintf(user, sizeof user, "%" PRIu64, id);
    Peer **slot = &s->peers;
    while (*slot && (*slot)->id != id) slot = &(*slot)->next;
    if (add && !*slot) {
        Peer *p = calloc(1, sizeof *p);
        if (!p) return false;
        p->receiver = daveDecryptorCreate();
        if (!p->receiver) { free(p); return false; }
        p->id = id;
        *slot = p;
        daveSessionAddRecognizedUser(s->group, user);
    } else if (!add && *slot) {
        Peer *p = *slot;
        *slot = p->next;
        daveSessionRemoveRecognizedUser(s->group, user);
        daveDecryptorDestroy(p->receiver);
        free(p);
    }
    return true;
}

void db_ssrc(Session *s, uint32_t ssrc) {
    s->ssrc = ssrc;
    daveEncryptorAssignSsrcToCodec(s->sender, ssrc, DAVE_CODEC_OPUS);
}

bool db_reply(Session *s, uint8_t *out, size_t len) {
    if (!s->reply || !len || len != s->length) return false;
    memcpy(out, s->reply, len);
    clear_reply(s);
    return true;
}

int64_t db_package(Session *s, uint16_t version) {
    if (!version || version > daveMaxSupportedProtocolVersion()) return -1;
    clear_reply(s);
    discard_pending(s);
    s->active = s->changed = s->failed = false;
    daveSessionInit(s->group, version, s->channel, s->self);
    if (!s->failed) daveSessionGetMarshalledKeyPackage(s->group, &s->reply, &s->length);
    return !s->failed && s->reply && s->length ? (int64_t)s->length : -1;
}

bool db_external(Session *s, const uint8_t *data, size_t len) {
    if (!len) return false;
    s->failed = false;
    daveSessionSetExternalSender(s->group, data, len);
    return !s->failed;
}

int64_t db_proposals(Session *s, const uint8_t *data, size_t len) {
    if (len < 2) return -1;
    clear_reply(s);
    s->failed = false;
    daveSessionProcessProposals(s->group, data, len, &s->reply, &s->length);
    return s->failed ? -1 : (int64_t)s->length;
}

int db_commit(Session *s, bool welcome, const uint8_t *data, size_t len) {
    if (!len) return -1;
    s->failed = false;
    if (welcome) {
        DAVEWelcomeResultHandle r = daveSessionProcessWelcome(s->group, data, len);
        if (!r) return -1;
        daveWelcomeResultDestroy(r);
    } else {
        DAVECommitResultHandle r = daveSessionProcessCommit(s->group, data, len);
        if (!r) return -1;
        bool ignored = daveCommitResultIsIgnored(r);
        bool failed = daveCommitResultIsFailed(r);
        daveCommitResultDestroy(r);
        if (ignored) return 0;
        if (failed) return -1;
    }
    if (s->failed) return -1;
    s->changed = true;
    return 1;
}

bool db_epoch(Session *s, uint16_t version) {
    if (!version || version > daveMaxSupportedProtocolVersion()) return false;
    discard_pending(s);
    daveSessionSetProtocolVersion(s->group, version);
    return true;
}

bool db_prepare(Session *s, uint16_t id, uint16_t version) {
    if (!version || version != daveSessionGetProtocolVersion(s->group)) return false;
    // Installing the same sender ratchet twice would reset its frame nonce.
    if (s->changed) {
        discard_pending(s);
        s->pending = daveSessionGetKeyRatchet(s->group, s->self);
        if (!s->pending) return false;
        for (Peer *p = s->peers; p; p = p->next) {
            char user[21];
            snprintf(user, sizeof user, "%" PRIu64, p->id);
            DAVEKeyRatchetHandle key = daveSessionGetKeyRatchet(s->group, user);
            if (!key) return false;
            daveDecryptorTransitionToKeyRatchet(p->receiver, key);
            daveKeyRatchetDestroy(key);
        }
        s->changed = false;
    }
    if (!s->pending && !s->active) return false;
    s->transition = id;
    s->prepared = true;
    return true;
}

bool db_execute(Session *s, uint16_t id) {
    if (!s->prepared || id != s->transition) return false;
    if (s->pending) daveEncryptorSetKeyRatchet(s->sender, s->pending);
    discard_pending(s);
    s->active = daveEncryptorHasKeyRatchet(s->sender);
    return s->active;
}

uint64_t db_encrypt(Session *s, uint32_t ssrc, const uint8_t *in, size_t len, uint8_t *out, size_t cap) {
    if (!s->active || !ssrc || ssrc != s->ssrc || !len || len > 65535 ||
        cap < daveEncryptorGetMaxCiphertextByteSize(s->sender, DAVE_MEDIA_TYPE_AUDIO, len)) return 0;
    size_t n = 0;
    return daveEncryptorEncrypt(s->sender, DAVE_MEDIA_TYPE_AUDIO, ssrc, in, len, out, cap, &n)
        == DAVE_ENCRYPTOR_RESULT_CODE_SUCCESS ? n : 0;
}

uint64_t db_decrypt(Session *s, uint64_t user, const uint8_t *in, size_t len, uint8_t *out, size_t cap) {
    if (!len || len > 65535 || cap < len) return 0;
    for (Peer *p = s->peers; p; p = p->next) {
        if (p->id != user) continue;
        size_t n = 0;
        return daveDecryptorDecrypt(p->receiver, DAVE_MEDIA_TYPE_AUDIO, in, len, out, cap, &n)
            == DAVE_DECRYPTOR_RESULT_CODE_SUCCESS ? n : 0;
    }
    return 0;
}
