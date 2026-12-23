# Spec 098 — Telas mais compactas e profissionais (densidade)

- **Status:** aprovada pelo Thiago (ordem de 23/12/2026)
- **Pedido (Thiago, com print de uma caixa de entrada em lista densa — `098-referencia-lista-densa.png`):** "em todos os
  setores do menu não precisa ser tão grande tudo da tela, pode diminuir mais, para caber bem organizado em uma tela só
  mais coisas, para não ficar rolando para baixo, com a cara mais profissional [...] não quero que diminua muito [...] a
  parte do painel os avisos não precisa ser tão grande [...] na controladoria poderia ser tipo o anexo."

Só visual: nenhuma regra de negócio, rota, contrato ou teste de função muda.

## Medidas (valem para todas as telas; telas.md continua valendo)

| Elemento | Antes (típico) | Agora |
|---|---|---|
| Texto de corpo e de lista | 14–16 px | **13 px** (13,5 no máximo) |
| Texto secundário/legenda | 13–14 px | **12 px** |
| Título da página | 24–30 px | **20 px**, semibold |
| Título de seção/cartão | 16–18 px | **14 px**, semibold |
| Número de destaque (KPI) | 36–48 px | **24–28 px** |
| Padding da página | 16–24 px | **16 px** lateral, 12–16 px topo |
| Padding de cartão | 16–24 px | **12 px** (14 no máximo) |
| Espaço entre blocos | 20–24 px | **12 px** |
| Linha de lista/tabela | 52–72 px | **36–40 px**, uma linha, texto cortado com "…" e `title` |
| Botão padrão / compacto | 40 / 36 px | **32 / 28 px** |
| Campo de formulário | 40 px | **32 px** |
| Item do menu lateral | 36–40 px | **30–32 px** |
| Cabeçalho do topo | 56–64 px | **48 px** |
| Ícone em linha | 20 px | **16 px** |

**Lista densa** (referência do print): linha de 36–40 px com divisória fina, status/ícone à esquerda, nome em
maiúsculas abreviado, colunas fixas alinhadas, etiquetas pequenas (anexos, tags) em linha, contador e data à direita;
as ações aparecem no hover (e no foco por teclado) no lugar da data, sem pular a linha.

**Meta:** em 1366×768, o conteúdo principal de cada tela cabe sem rolar com dados típicos (ou mostra pelo menos 12
linhas de lista). Não pode ficar apertado: área de clique mínima 28 px, contraste AA, foco visível.

## Agente integrado

Sem mudança: é só aparência.

## Critérios

1. Cada tela do menu conferida em 1366×768, claro e escuro, antes e depois.
2. Nenhum teste de função quebra; testes que dependiam de classe visual são ajustados.
