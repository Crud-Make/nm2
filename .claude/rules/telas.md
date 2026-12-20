---
paths:
  - "web/**"
---

# Tela sem cara de IA (Thiago, 23/10/2026)

A tela tem que parecer feita por quem conhece o escritório de advocacia, não por um template. Vale para gente e agente.

## Antes de escrever

- Reuse os tokens de `web/src/app/estilos.css`, os componentes de `web/src/ui/` e o `.interface-design/system.md`. Sistema visual novo, não.
- Quem usa, com que pressa, em que aparelho, para fazer o quê? Atendente no meio do atendimento não é o dono conferindo o mês.
- Vocabulário do escritório, exato: cliente, processo, movimentação, prazo, audiência, assumir, devolver, conectar.
  Nada de "Bem-vindo de volta!", "Insights", "Explorar".

## Proibido (cara de IA)

- Degradê roxo, azul ou índigo; vidro; brilho; sombra colorida. Canal aparece numa linha fina e no balão, nunca na barra inteira.
- Sparkle, estrela ou cérebro para "IA"; selo "IA" ou "Powered by AI" (regra do produto: nunca mostrar IA na tela).
- Três cards simétricos com ícone, título e frase genérica; card dentro de card; `rounded-2xl` com sombra em tudo.
  Sombra só no que flutua (menu, seletor, modal); painel e lista usam borda fina ou divisor.
- Hero, texto de marketing, "Comece agora" dentro da ferramenta.
- Emoji como ícone de função; ilustração de estado vazio (uma frase direta basta).
- Número decorativo ou métrica inventada; tooltip explicando o óbvio; toast para tudo (erro fica perto do campo).
- Lorem, "Título aqui", dado falso com cara de real (só o modo mock usa exemplo, e com cara de exemplo).

## Paleta da plataforma (Thiago, 17/12/2026)

"Essa é a paleta de cores da plataforma, sempre que eu pedir um design na plataforma faça com base nela para ficar um
mix profissional de tonalidades de azul." Todo design novo ou refeito usa estes cinco azuis (e neutros), com papel fixo:

| Nome | Hex | Papel |
|---|---|---|
| Midnight Navy | `#00041c` | faixas e cabeçalhos escuros, fundo do tema escuro, texto forte sobre Ice Blue |
| Royal Deep Blue | `#001b7f` | títulos de seção, botão primário no claro, dia de hoje, barra principal dos gráficos |
| Electric Blue | `#0045d5` | ação e destaque (link, seleção, foco, botão primário ao passar o mouse) |
| Skyline Blue | `#349dff` | destaque no tema escuro, séries secundárias, indicadores |
| Ice Blue | `#9dd5fa` | fundos suaves (10–25% de opacidade no claro), trilhos de barra, texto sobre Midnight Navy |

### Destaque quente: laranja pastel (Thiago, 20/12/2026, spec 093)

"misturar na plataforma inteira também tons de laranja, pastel, em algumas situações mais específicas." Um só papel,
nunca para erro, atenção ou ação primária (essas continuam verde/âmbar/vermelho e azul):

| Token | Claro | Escuro | Papel |
|---|---|---|---|
| `--quente-suave` (`bg-quente-suave`) | `#fff1e6` | `rgb(244 162 97 / 0.14)` | fundo de chip ou ícone |
| `--quente` (`text-quente`, `border-quente`) | `#f4a261` | `#f4a261` | linha fina, ícone |
| `--quente-texto` (`text-quente-texto`) | `#8a3b0f` | `#ffc79a` | texto sobre o fundo suave |

Onde: fonte externa oficial (link de planalto, tribunal), atalho, sugestão. No máximo um elemento quente por bloco.

- Texto branco só sobre Midnight Navy, Royal Deep Blue e Electric Blue; sobre Skyline e Ice, texto Midnight Navy.
- Gráficos: escala sequencial dentro da paleta (Royal → Electric → Skyline → Ice), nunca arco-íris.
- Verde, âmbar e vermelho continuam só para certo, atenção e erro, com texto junto.

- Dados primeiro: lista densa, números à direita com `tabular-nums`, totais visíveis.
- Formato brasileiro: R$ 1.234,56; data dd/mm/aaaa; hora hh:mm (24 h); fuso America/Sao_Paulo.
- Cor: a paleta acima; nas telas antigas, o azul do NM ONE (`--canal-acento`) ou a do canal aberto; o resto neutro. Verde e vermelho só
  para certo e errado, sempre com texto junto.
- Hierarquia por tipografia e espaço, não por caixa em volta de tudo.
- Ação = verbo + objeto: "Assumir conversa", "Trocar token", "Ligar a um cliente"; nunca "Continuar" ou "Explorar".
- Estados com texto específico: vazio ("Nenhuma conversa precisa de você agora"), carregando (esqueleto no formato
  real), erro (o que aconteceu e o que fazer).
- Copy curta, no tom do escritório: sem exclamação, sem "incrível", sem "ops".

## Trava automática (scanner `unslop-ui`)

- `python3 -I scripts/unslop-scan.py web/src` roda no CI (job `web`): achado **alto** reprova o build (roxo de IA,
  texto em degradê, degradê roxo-azul, cartão padrão do shadcn, creme com serif); **médio** só avisa (cantos muito
  redondos, emoji como ícone, fonte padrão, animação de enfeite) e se resolve olhando a tela.
- Rode antes do PR que mexe em tela. Escolha deliberada que o scanner acusa leva `unslop-ignore: <motivo>` na mesma
  linha (ex.: a lista do seletor de emoji). Sem motivo escrito, não vale.
- O scanner não vê layout, espaçamento nem texto estourando: isso é o "olhou no navegador" abaixo.

## Antes de dar por pronto

- [ ] Reusou tokens e componentes?
- [ ] Termos do escritório?
- [ ] Datas, horas e valores no formato brasileiro, alinhados?
- [ ] No máximo uma cor de destaque?
- [ ] Nenhum degradê, sparkle, emoji decorativo ou "IA" escrito? `scripts/unslop-scan.py web/src` sem achado alto?
- [ ] Vazio, carregando e erro com texto específico?
- [ ] Funciona na largura do aparelho de quem usa (celular para a caixa de entrada)?
- [ ] **Olhou a tela no navegador** (claro e escuro) antes do PR? Teste verde não prova cara de ferramenta.

Ao entregar: uma ou duas frases do que mudou e onde; se escolheu um padrão visual, qual e por quê, numa linha.
