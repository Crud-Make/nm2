# 018 — Provedor de transcrição de áudio

- **Status:** proposta padrão da spec 050 ("Decisões técnicas"), que é migração do NM ONE (AGENTS.md, princípio 2)
- **Contexto:** o parecer de ligação (spec 050) precisa do texto do áudio. A decisão 010 cobre só o modelo de texto e
  a Anthropic não transcreve áudio; é peça nova (AGENTS.md, princípio 7).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Provedor | OpenAI `whisper-1`, o mesmo do NM ONE (`supabase/functions/ia-parecer-ligacao/index.ts:29`) | Soniox em tempo real (fora da spec 050) |
| Chave | A da OpenAI na Central de chaves (spec 025), a mesma do embedding (decisão 012) | Chave do próprio escritório (`index.ts:259`) |
| Onde mora | `back/internal/plataforma/transcricao/`, atrás de `Transcrever(ctx, nome, audio)` | Chamada no módulo da ligação |
| Duração | `response_format=verbose_json` (`duration`) para o custo; antes da chamada, `ffprobe` (decisão 008) barra o áudio abaixo de 10 s | Estimar pelo tamanho do arquivo (`index.ts:129`) |
| Custo | US$ 0,006 por minuto ([whisper-1](https://developers.openai.com/api/docs/models/whisper-1)), somado ao gasto da IA do escritório (spec 023) | Custo invisível |

## Consequências

- Sem a chave da OpenAI, a ligação fica `falhou` sem nova tentativa e a Central mostra o aviso (spec 025).
- O áudio é dado sensível (voz, saúde, benefício): vai à OpenAI só para transcrever; conferir os termos de dados da
  API antes do 1º escritório, como na decisão 012.
- Trocar de provedor é trocar a implementação do pacote; o módulo `ligacao` depende só da interface.
