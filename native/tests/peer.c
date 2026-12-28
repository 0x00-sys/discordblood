#include <assert.h>
#include "external_sender_wrapper.h"
#include "../dave.c"

static void exchange(Session *a, Session *b) {
    const uint8_t opus[] = {0xf8, 0xff, 0xfd};
    uint8_t encrypted[128], plain[128];
    size_t n = db_encrypt(a, a->ssrc, opus, sizeof opus, encrypted, sizeof encrypted);
    assert(n > sizeof opus && encrypted[n - 1] == 0xfa && encrypted[n - 2] == 0xfa);
    uint64_t id = strtoull(a->self, NULL, 10);
    assert(!db_decrypt(b, 4567, encrypted, n, plain, sizeof plain));
    encrypted[0] ^= 1;
    assert(!db_decrypt(b, id, encrypted, n, plain, sizeof plain));
    encrypted[0] ^= 1;
    assert(db_decrypt(b, id, encrypted, n, plain, sizeof plain) == sizeof opus);
    assert(!memcmp(plain, opus, sizeof opus));
    assert(!db_decrypt(b, id, encrypted, n, plain, sizeof plain));
}

int main(void) {
    Session *a = db_create(7, 42), *b = db_create(9, 42);
    assert(a && b);
    db_ssrc(a, 123);
    db_ssrc(b, 456);
    assert(db_peer(a, 9, true) && db_peer(b, 7, true));
    DAVEExternalSenderHandle server = daveExternalSenderCreate(42);
    uint8_t *external, *proposal, *commit, *welcome;
    size_t ne, np, nc, nw;
    daveExternalSenderGetMarshalledExternalSender(server, &external, &ne);
    assert(db_external(a, external, ne));
    assert(db_package(a, 1) > 0 && db_package(b, 1) > 0);
    assert(db_external(b, external, ne));
    daveExternalSenderProposeAdd(server, 0, b->reply, b->length, &proposal, &np);
    assert(db_proposals(a, proposal, np) > 0);
    daveExternalSenderSplitCommitWelcome(server, a->reply, a->length, &commit, &nc, &welcome, &nw);
    assert(db_commit(a, false, commit, nc) == 1 && db_commit(b, true, welcome, nw) == 1);
    assert(db_prepare(a, 0, 1) && db_prepare(b, 12, 1));
    assert(!db_execute(b, 11) && db_execute(a, 0));
    exchange(a, b);
    assert(db_execute(b, 12) && !db_execute(b, 12));
    exchange(b, a);
    assert(db_prepare(a, 13, 1) && db_execute(a, 13));
    exchange(a, b);
    Session *c = db_create(11, 42);
    assert(c && db_external(c, external, ne));
    db_ssrc(c, 789);
    assert(db_peer(a, 11, true) && db_peer(b, 11, true));
    assert(db_peer(c, 7, true) && db_peer(c, 9, true));
    assert(db_package(c, 1) > 0);
    free(proposal);
    free(commit);
    free(welcome);
    daveExternalSenderProposeAdd(server, 1, c->reply, c->length, &proposal, &np);
    assert(db_proposals(a, proposal, np) > 0 && db_proposals(b, proposal, np) > 0);
    daveExternalSenderSplitCommitWelcome(server, a->reply, a->length, &commit, &nc, &welcome, &nw);
    assert(db_commit(a, false, commit, nc) == 1 && db_commit(b, false, commit, nc) == 1);
    assert(db_commit(c, true, welcome, nw) == 1);
    assert(db_prepare(a, 14, 1) && db_prepare(b, 14, 1) && db_prepare(c, 14, 1));
    exchange(a, b);
    assert(db_execute(a, 14));
    exchange(a, b);
    assert(db_execute(b, 14) && db_execute(c, 14));
    exchange(c, a);
    exchange(b, c);
    assert(db_peer(b, 11, false) && db_peer(b, 7, false));
    assert(!b->peers);
    db_destroy(a);
    db_destroy(b);
    db_destroy(c);
    free(external);
    free(proposal);
    free(commit);
    free(welcome);
    daveExternalSenderDestroy(server);
    puts("DAVE peer exchange passed");
}
