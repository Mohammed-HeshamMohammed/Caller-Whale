#include "bridge.h"

#include <cstdlib>
#include <cstring>
#include <memory>
#include <string>
#include <vector>

#include <ctranslate2/translator.h>
#include <sentencepiece_processor.h>

struct cw_translator {
  std::unique_ptr<ctranslate2::Translator> model;
  sentencepiece::SentencePieceProcessor vocab;
};

static char *copy(const std::string &s) {
  char *p = static_cast<char *>(std::malloc(s.size() + 1));
  if (p) std::memcpy(p, s.c_str(), s.size() + 1);
  return p;
}

extern "C" cw_translator *cw_open(const char *model_dir, int threads, char **error) {
  try {
    auto t = std::make_unique<cw_translator>();
    const std::string dir(model_dir);
    const auto status = t->vocab.Load(dir + "/vocab.spm");
    if (!status.ok()) {
      *error = copy("vocabulary: " + status.ToString());
      return nullptr;
    }
    ctranslate2::ReplicaPoolConfig pool;
    pool.num_threads_per_replica = threads > 0 ? threads : 1;
    t->model = std::make_unique<ctranslate2::Translator>(dir, ctranslate2::Device::CPU, ctranslate2::ComputeType::INT8,
                                                         std::vector<int>{0}, false, pool);
    return t.release();
  } catch (const std::exception &e) {
    *error = copy(e.what());
    return nullptr;
  }
}

extern "C" char *cw_translate(cw_translator *t, const char *text, int beam, char **error) {
  try {
    std::vector<std::string> pieces;
    t->vocab.Encode(text, &pieces);
    if (pieces.empty()) return copy("");
    ctranslate2::TranslationOptions options;
    options.beam_size = beam > 0 ? beam : 2;
    options.max_decoding_length = std::min<size_t>(512, 2 * pieces.size() + 20);
    const auto results = t->model->translate_batch({pieces}, options);
    std::string out;
    t->vocab.Decode(results.at(0).output(), &out);
    return copy(out);
  } catch (const std::exception &e) {
    *error = copy(e.what());
    return nullptr;
  }
}

extern "C" void cw_close(cw_translator *t) { delete t; }
extern "C" void cw_free(char *p) { std::free(p); }
