# Sistema visual do NM 2.0

Direção aprovada pelo Thiago em 23/10/2026. Toda tela nova segue isto; mudar exige o ok dele.

- **Sensação:** tela calma de trabalho para a equipe que supervisiona o atendimento automático. Nada de cara de sistema legado.
- **Base:** clara e neutra. Canvas `#F6F7F9`, painéis `#FFFFFF`, item aberto `#EEF0F3`, hover `rgba(15,23,42,.05)`.
- **Texto (4 níveis):** `#0F172A` · `#334155` · `#5E6A7E` · `#94A3B8` (o último só em texto ≥ 18px ou decorativo).
- **Cor do canal só como acento (~10%)**, por `data-canal` no layout: WhatsApp `#00A884` (traço) / `#007A63` (texto e botão); Instagram `#D62976` / `#C2246A`, degradê só na bolha enviada e no anel do avatar; neutro `#0F172A`. Nunca pintar cabeçalho inteiro.
- **Profundidade:** bordas `rgba(15,23,42,.08)`; sombra de anel sutil em elementos que flutuam; sem borda dura.
- **Tipografia:** Geist auto-hospedada; 11 · 12 · 13 · 14 · 15 px; hierarquia por peso (400/500/600) e cor; `tabular-nums` em horas e contadores.
- **Espaço:** base 4px. Cabeçalho 56px; menu 232px aberto ou trilho 64px; lista 340px; histórico centrado em 760px; cabeçalho da conversa 64px; rodapé 44px.
- **Conversa:** bolha `max-width: min(68ch, 75%)`, raio 18px com 6px no canto do remetente, 2px entre mensagens do mesmo grupo e 14px entre grupos, separador de dia em pílula.
- **Foco:** a aba "Precisa de você", com contador e tempo de espera âmbar `#B45309` sobre `#FEF3C7`.
- **Proibido:** selo ou texto "IA" visível; dado inventado na tela; tema escuro sem pedido.
