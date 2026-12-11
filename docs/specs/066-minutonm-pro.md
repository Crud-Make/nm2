# 066 — MinutoNM PRO: o que a 056 deixou de fora

- **Status:** aprovada pelo Thiago (ordem de 11/12/2026: "fazer o que ficou de fora")

## Definição do dono

- **Quem usa:** advogados do escritório no MinutoNM (`web/src/features/minutonm`, `api/internal/minutas`).
- **Por quê:** a 056 fechou a paridade com o plano pago do MinutaIA e deixou de fora o pacote PRO e extras
  (`docs/specs/056-minutonm-2.md`, "Fora do escopo"). O Thiago pediu tudo.
- **Zero trabalho manual:** a IA pesquisa, compara e prepara; o advogado revisa.

## Partes (padrão proposto; cada parte ligável e independente)

| Parte | O que entra | Migration |
|---|---|---|
| 066-A Jurisprudência | busca de jurisprudência pela pesquisa web da decisão 022, restrita a sites de tribunais (stf, stj, tst, tjs, trfs); resultados com ementa, tribunal, número, data e link; a minuta cita só o que entrou ("Veio de") | 0186 |
| 066-B Teses | banco de teses do escritório (título, área, texto, fundamentos); a IA sugere teses ao gerar e o advogado insere; criar tese a partir de trecho da minuta | 0187 |
| 066-C Consenso | gerar o mesmo pedido com 2 a 3 modelos e uma síntese que aponta acordos e divergências; custo somado no gasto da IA | 0188 |
| 066-D Autocompletar | no editor, sugestão de continuação do parágrafo (aceitar com Tab), com o contexto da minuta | — |
| 066-E DEEP | pesquisa profunda antes de gerar: plano de pesquisa, várias buscas (legislação, jurisprudência, base do escritório), relatório com fontes que vira contexto | 0189 |
| 066-F Jurimetria | estatística dos processos do próprio escritório por vara, juiz, assunto e resultado (dados de `processos`), usada como contexto e num painel | — |
| 066-G Visual Law | quadros-resumo, linha do tempo e destaques no .docx gerado | — |
| 066-H Leitura em voz alta | ouvir a minuta (TTS do provedor da decisão 018) | — |
| 066-I Google Drive | importar documento do Drive como fonte e exportar a minuta para o Drive (OAuth do Google já usado na agenda) | 0190 |
| 066-J Prints, NatJus e PNCP | galeria de prints do processo como fonte; consulta a notas técnicas NatJus e a contratações do PNCP como fonte | 0191 |

ON (gestão processual) não entra: o NM 2.0 já tem o módulo de processos. Extensão Conecta (Word/Google Docs/tribunais) não
entra: é outro produto (extensão de navegador).

## 066-I: escopos do Google Drive

- Escopos `drive.readonly` (buscar e baixar sem o Google Picker) e `drive.file` (criar o .docx exportado).
  `drive.readonly` é **restrito**: em produção o app OAuth precisa da verificação do Google com avaliação de segurança
  (https://developers.google.com/workspace/drive/api/guides/api-specific-auth). Até lá, só usuários de teste do app conectam.
- Retorno do OAuth em `GOOGLE_DRIVE_REDIRECT_URL` (`/v1/minutas/drive/retorno`), cadastrado no mesmo app da agenda.

## Regras comuns

- Tenant filtrado em tudo; segredo de justiça segue a 019 item 15 (nada sigiloso vai para pesquisa externa).
- Toda chamada de IA soma no gasto (decisão 010/023) e respeita o teto.
- Fonte externa fora do ar: a geração segue sem ela e diz o que faltou.
- Contrato só acrescenta; cada ferramenta nova tem `x-agente` (o agente de minutas usa) ou motivo.

## Agente integrado

- **Tipo:** AI-Powered Feature (potencializa a escrita do advogado).
- **Não pode:** citar fonte que não entrou no contexto; mandar processo sigiloso para pesquisa externa.
