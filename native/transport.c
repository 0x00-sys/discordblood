#include <sodium.h>
#include <stdbool.h>

int db_modes(void) {
    if (sodium_init() < 0) return 0;
    return crypto_aead_aes256gcm_is_available() ? 3 : 1;
}

bool db_packet(bool seal, const unsigned char *key, size_t k, const unsigned char *nonce, size_t n,
               const unsigned char *header, size_t h, const unsigned char *input, size_t len,
               unsigned char *output, size_t cap) {
    if (k != 32 || h < 12 || len > 65535 || !len || (!seal && len <= 16) ||
        cap != (seal ? len + 16 : len - 16) || sodium_init() < 0) return false;
    unsigned long long written = 0;
    int result;
    if (n == crypto_aead_xchacha20poly1305_ietf_NPUBBYTES) {
        result = seal
            ? crypto_aead_xchacha20poly1305_ietf_encrypt(output, &written, input, len, header, h, NULL, nonce, key)
            : crypto_aead_xchacha20poly1305_ietf_decrypt(output, &written, NULL, input, len, header, h, nonce, key);
    } else if (n == crypto_aead_aes256gcm_NPUBBYTES && crypto_aead_aes256gcm_is_available()) {
        result = seal
            ? crypto_aead_aes256gcm_encrypt(output, &written, input, len, header, h, NULL, nonce, key)
            : crypto_aead_aes256gcm_decrypt(output, &written, NULL, input, len, header, h, nonce, key);
    } else return false;
    return result == 0 && written == cap;
}
