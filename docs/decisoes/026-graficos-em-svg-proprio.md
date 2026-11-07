# 026 — Gráficos em SVG próprio, sem biblioteca

- **Status:** aceita (orquestradora, 07/11/2026, parte 055-I)
- **Contexto:** os painéis do ClickNM (055-I) precisam de barras, linhas, pizza e bateria. O front não tem biblioteca
  de gráfico. Uma biblioteca (Recharts, ECharts) traz centenas de KB e um tema próprio que briga com o `telas.md`.
- **Decisão:** os gráficos são componentes React que desenham SVG, em `web/src/ui/grafico/`. São quatro formas
  (barras, linhas, pizza, bateria), alimentadas pelo mesmo formato `{rotulo, valor, cor?}[]` (linhas: `{x, y}[]` por
  série), com as cores dos tokens do tema e `<title>` em cada marca, para acessibilidade e dica.
- **Consequências:**
  - zero dependência nova;
  - não há zoom, pan nem animação, o que o painel não precisa;
  - outra forma de gráfico precisa de componente novo nesta pasta;
  - se um dia a necessidade for analítica pesada, a troca por biblioteca vira decisão nova.
