# Melhorar o MinutoNM (spec 019) — diagnóstico de 25/10/2026

Base: `main` em `8666003`. A parte (a) da spec 019 está no ar (PR #114); (b) e (c) não começaram.
O diagnóstico só leu o código. Nenhum teste foi rodado, e a VPS não foi conferida.

## Recomendadas (maior impacto por menor custo)

1. Pôr a `ANTHROPIC_API_KEY` na VPS e conferir o `poppler-utils` e o `tesseract-ocr-por`. Sem eles nada é gerado nem lido.
2. Sem OCR no servidor, dizer isso na tela e na Central, e não "arquivo ilegível" depois de horas em `extraindo`.
3. Mostrar o erro quando a lista de documentos não carrega no formulário.
4. Testar o modelo de peça na geração e o limite de 2.000 páginas.
5. Parte (c): o agente gera a minuta ao fechar o atendimento, com as ferramentas `gerar_minuta` e `listar_minutas` ligadas.

## Lacunas

| # | Lacuna | Tipo | Evidência | Impacto | Custo |
|---|---|---|---|---|---|
| 1 | Geração sem chave na VPS; OCR na VPS não conferido | Falha sem tratamento (no ar) | memória `minutonm-estado`; `cmd/nm/agente.go:20-24`; nenhum Dockerfile ou script instala o poppler | alto: hoje nenhuma minuta é gerada | pequena (Thiago cola a chave) |
| 2 | Sem binário de OCR, o arquivo fica em `extraindo` e depois vira "ilegível, envie de novo", sem aviso na Central | Falha sem tratamento | `back/internal/minutas/ler_pdf.go` (`rodar`), `extrair.go`; o `ExtrairArgs` usa o padrão de tentativas do River | alto: o advogado reenvia um arquivo bom | pequena |
| 3 | O formulário esconde a lista de documentos quando ela carrega ou falha (`null`) | Tela | `web/src/features/minutonm/componentes/formulario-de-minuta.tsx` (`EscolhaDosDocumentos`) | médio: o advogado pode gerar a minuta sem o processo | pequena |
| 4 | Modelo de peça entrando no prompt: sem teste | Não cumpre a spec (item 3, teste) | `gerar_test.go` nunca usa `modeloId` | médio | pequena |
| 5 | Ramo `grande_demais` (>2.000 páginas): sem teste | Não cumpre a spec (item 2, teste) | nenhum `*_test.go` cobre esse ramo; `arquivos.go:20` | baixo | pequena |
| 6 | Citação garantida só pelo prompt; nenhum teste confere que o prompt traz a regra | Não cumpre a spec (item 6, teste) | `contexto.go` (`instrucoesMinuta`) | médio: uma citação inventada vai para a peça | pequena |
| 7 | O PDF sai pelo `window.print()`; a spec diz "exportação para PDF" | Não cumpre a spec (item 8, parcial) | `editor/componentes/exportar.tsx` | baixo: funciona, mas depende do navegador | pequena (aviso) ou spec nova (PDF no servidor) |
| 8 | Na ficha do cliente não há aba "MinutoNM"; existe só o botão no cabeçalho da conversa | Não cumpre a spec ("O que a pessoa vê") | `cabecalho-da-conversa.tsx:43`; a memória diz que a ficha não existe no front | baixo, enquanto não houver ficha | depende da tela da ficha |
| 9 | O agente não gera minuta ao fechar o atendimento; o contrato declara `gerar_minuta`, mas `agente/ferramentas.go` não a tem | Trabalho manual que sobrou / Sem ferramenta do agente (item 11) | `contrato/openapi.yaml:2726`; `back/internal/agente/ferramentas.go` | alto: o advogado ainda precisa pedir cada minuta | spec 019 parte (c) (já aprovada) |
| 10 | Estilo do advogado e habilidades legíveis | Não cumpre a spec (itens 4 e 5) | parte (b) | médio | parte (b) |
| 11 | Geração em lote | Não cumpre a spec (item 9) | parte (b) | A DEFINIR (não se sabe quantos casos iguais o escritório tem) | parte (b) |
| 12 | Métrica principal (minutas exportadas por mês, custo por minuta) só sai no log; não há tela | Ideia nova / Valor e medição | `slog.Info` em `gerar.go` e no docx | médio: é o dado que decide o cancelamento do MinutaIA | pequena |
| 13 | Minuta pronta não abre aviso "pronta para revisão" na Central | Trabalho manual que sobrou | nm-connect `lib/propostas/aviso-de-revisao.ts:22-57` | médio, com o item 9 | junto da parte (c) |
| 14 | O anonimizador não confere o texto depois da tarja (guarda de vazamento) | Ideia nova | nm-connect `lib/ai/anonymize/index.ts:161` (`detectResidualPii`) | médio: dado pessoal de terceiro vai ao provedor | pequena |
