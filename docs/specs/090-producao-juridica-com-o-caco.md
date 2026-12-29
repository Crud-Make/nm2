# 090 — Produção Jurídica com o Caco (5 abas, igual à imagem)

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)

## Definição do dono

- **Quem usa:** advogados e estagiários do escritório.
- **Por quê:** "toda a produção documental do escritório acontece em um único ambiente".
- **A ideia (18/12/2026, com imagem de referência):** página Produção Jurídica com abas Petições com IA, Contratos,
  Documentos Jurídicos, Ofícios e Comunicações, Outros Documentos; o Caco é o núcleo de todas as abas (interpreta o
  pedido, usa anexos, dados de cliente e processo, legislação e jurisprudência sem inventar, ajusta e reescreve trechos);
  Produções Recentes (documento, cliente/processo, data, responsável, abrir/editar/baixar/excluir); Atalhos Rápidos
  (nova petição, contrato, ofício, procuração, declaração, parecer); salvar no CRM, vincular a cliente e processo,
  histórico por usuário, Word e PDF, salvamento automático, responsável identificado.
- **O que a pessoa vê:** "QUERO QUE FAÇA O MAXIMO PARECIDO POSSIVEL COM A IMAGEM ANEXA AQUI, SEGUINDO ESSE MESMO DESIGN
  E CORES". Exceção às regras de `telas.md` pedida pelo próprio Thiago nesta tela: o nome "Caco IA", a aba
  "Petição com IA", o ícone de brilho e o cartão em degradê azul-roxo da imagem são mantidos.

## O que já existe (aproveitado)

`documentos_producao` (cliente, processo, autor, versão, status), editor e Produções da spec 034; a conversa jurídica com
anexo e as regras anti-invenção (`producao/ia_juridica_prompt.go`); anonimização e teto de gasto (spec 023/025);
exportação Word/PDF das minutas (`minutas/exportar_docx.go`, `exportar_pdf.go`). Os modelos com {{marcadores}}
continuam: cada aba mostra os modelos da categoria abaixo do pedido ao Caco.

## Comportamento esperado

1. **Abas.** Petições (petição inicial, manifestação, recurso, contestação, réplica, outra peça), Contratos (honorários,
   prestação de serviços, acordo, outro), Documentos Jurídicos (procuração, declaração, requerimento, termo,
   autorização, outro), Ofícios e Comunicações (ofício, notificação extrajudicial, comunicação institucional,
   solicitação administrativa), Outros (parecer jurídico, relatório, personalizado). A aba vira `categoria`.
2. **Redigir com o Caco.** Dado o pedido (até 8.000 caracteres), a categoria, o tipo, a área (opcional), cliente e/ou
   processo (opcionais) e anexos (até 5, o texto extraído no navegador, até 60.000 caracteres no total), quando a
   pessoa clica "Gerar", então o Caco redige o documento usando a qualificação do cliente e os dados do processo,
   grava em `documentos_producao` (rascunho, origem `caco`, autor = quem pediu) e abre no editor. Lei e jurisprudência:
   só o que veio do acervo de leis/jurisprudência do Caco; o que não for conferido sai `[CONFERIR: tema]`; nunca
   inventa número de processo, artigo ou precedente. Dado do cliente que falta sai `[marcador]`.
3. **Reescrever trecho.** Dado um trecho selecionado no editor e uma instrução, o Caco devolve o trecho reescrito; a
   pessoa aceita ou descarta.
4. **Salvamento automático.** O editor salva 2 s depois da última tecla (PUT com versão; 409 mostra conflito).
5. **Word e PDF** de qualquer documento da Produção.
6. **Produções recentes:** documento, cliente ou processo, data, responsável, ações abrir, editar, baixar (Word/PDF),
   excluir. Filtro "Meus documentos" / "Todos" e por categoria.
7. **Atalhos rápidos** abrem a aba certa com o tipo já escolhido.
8. **Falhas:** sem chave do modelo 503; teto de gasto 402/429 conforme o padrão; cliente/processo de outro escritório
   404; geração passou de 120 s: 504 e nada é gravado.
9. **Texto pela metade** (28/12/2026). Dado que a IA parou no limite de tamanho, o rascunho é gravado com o que veio e a
   marca `[TEXTO INCOMPLETO: ...]` no ponto em que ela parou; a tela avisa enquanto a marca existir. Reescrever um trecho
   que volta pela metade dá 503 e o texto da pessoa fica como estava.

## Dados

Migration 0220, módulo producao: `documentos_producao` ganha `categoria text NOT NULL` (peticao|contrato|documento|
oficio|outro; backfill pelo `tipo`), `tipo_documento text`, `area text`, `origem text NOT NULL DEFAULT 'modelo'`
(modelo|caco). Índice `(tenant_id, autor_id, atualizado_em DESC)`.

## API

- `POST /v1/documentos-producao/redigir` (`x-agente: redigir_documento`).
- `POST /v1/documentos-producao/{id}/reescrever-trecho`.
- `GET /v1/documentos-producao/{id}/docx` e `/pdf`.
- `GET /v1/documentos-producao` ganha `categoria` e `meus`.

## Agente integrado

- **Tipo:** Embedded AI Agent (o Caco embutido na tela) + ferramenta `redigir_documento` para o Caco do chat.
- Não pode protocolar, enviar ao cliente nem apagar documento.
- Pedido no chat, o documento sai de um job (fila `demorada`): um por pessoa de cada vez, atravessa o reinício do servidor com um rascunho e um aviso só; falha da IA, teto do mês e pedido inválido avisam na hora e não repetem.
- **Teste:** redigir grava rascunho com autor, categoria e origem `caco`; prompt leva os dados do cliente.
