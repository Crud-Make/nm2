# Sistema visual do NM 2.0

Direção aprovada pelo Thiago em 23/10/2026. Toda tela nova segue isto; mudar exige o ok dele.

- **Sensação:** tela calma de trabalho para a equipe que supervisiona o atendimento automático. Nada de cara de sistema legado.
- **Base:** clara e neutra. Canvas `#F6F7F9`, painéis `#FFFFFF`, item aberto `#EEF0F3`, hover `rgba(15,23,42,.05)`.
- **Texto (4 níveis):** `#0F172A` · `#334155` · `#5E6A7E` · `#94A3B8` (o último só em texto ≥ 18px ou decorativo).
- **A tela inteira veste o canal da conversa aberta** (pedido do Thiago): WhatsApp = cabeçalho `#008069`, fundo `#F0F2F5`, chat `#EFEAE2`, bolha enviada `#D9FDD3`, raio 10px; Instagram = cabeçalho no degradê da marca, fundo e chat brancos, bolha recebida `#EFEFEF`, enviada no degradê do Direct, raio 20px; sem conversa nem filtro, neutro.
- **Profundidade e cantos:** lista e conversa são cartões arredondados (`rounded-2xl`, 16px) com sombra sutil, 8px de respiro entre eles e da borda; bordas internas `rgba(15,23,42,.08)`; nada de painel quadrado encostado.
- **Tipografia:** Geist auto-hospedada; 11 · 12 · 13 · 14 · 15 px; hierarquia por peso (400/500/600) e cor; `tabular-nums` em horas e contadores.
- **Espaço:** base 4px. Cabeçalho 56px; menu 232px aberto ou trilho 64px; lista 340px arrastável (280–560px, lembrada no navegador); histórico centrado em 760px; cabeçalho da conversa 64px; rodapé 44px.
- **Conversa:** bolha `max-width: min(68ch, 75%)`, raio 18px com 6px no canto do remetente, 2px entre mensagens do mesmo grupo e 14px entre grupos, separador de dia em pílula.
- **Foco:** a aba "Fila" (primeira das quatro: Fila, Minhas, Automático, Todas; spec 012), com contador e tempo de espera âmbar `#B45309` sobre `#FEF3C7`; o âmbar só aparece na Fila com alguém esperando.
- **Modo escuro (23/10, pedido do Thiago):** Claro / Escuro / Sistema (escolha no menu do perfil), padrão Sistema (segue o aparelho ao vivo), lembrada no navegador; `data-tema="escuro"` no `<html>`, `color-scheme: dark`, o login também segue. A tela continua vestindo o canal.
  - Neutro: fundo `#0B0F14`, cartões `#11161D`, item aberto `#1A212B`, bordas `rgb(255 255 255 / .08)`, texto `#E6EAF0` · `#C2C9D3` · `#8A94A3` · `#5B6573`; sombra só como anel `0 0 0 1px rgb(255 255 255 / .06)`.
  - WhatsApp (WhatsApp Web escuro): cabeçalho `#202C33` com texto `#E9EDEF`, fundo `#111B21`, chat `#0B141A`, bolha recebida `#202C33` e enviada `#005C4B` com texto `#E9EDEF`, acento `#00A884` (botão com texto `#111B21`).
  - Instagram: cabeçalho e bolha enviada mantêm os degradês da marca, fundo e chat `#000000`, cartões `#0A0A0A`, bolha recebida `#262626` com texto `#F5F5F5`, acento `#E1306C` (botão com texto preto: branco sobre o rosa não passa AA).
  - Espera âmbar: `#FBBF24` sobre `rgb(251 191 36 / .12)`. Contraste AA em todos os pares de texto.
- **Proibido:** selo ou texto "IA" visível; dado inventado na tela.
