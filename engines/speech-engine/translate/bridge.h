// A small C face on CTranslate2 and SentencePiece (C++), so the Go engine can translate in-process.
#ifndef CALLERWHALE_TRANSLATE_BRIDGE_H
#define CALLERWHALE_TRANSLATE_BRIDGE_H
#ifdef __cplusplus
extern "C" {
#endif

typedef struct cw_translator cw_translator;

// cw_open loads a converted pair folder (model.bin, vocab.spm). It returns NULL and sets *error (free it with cw_free) when it cannot.
cw_translator *cw_open(const char *model_dir, int threads, char **error);
// cw_translate returns the translation of one line, or NULL and *error. Free the result with cw_free.
char *cw_translate(cw_translator *t, const char *text, int beam, char **error);
void cw_close(cw_translator *t);
void cw_free(char *p);

#ifdef __cplusplus
}
#endif
#endif
