# 081 — Agenda de audiências: término, blocos no horário, Caco com a logo e a paleta

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026). Continua as specs 079 e 080.

## Definição do dono

Thiago, 17/12/2026 (com a paleta Midnight Navy `#00041c`, Royal Deep Blue `#001b7f`, Electric Blue `#0045d5`,
Skyline Blue `#349dff`, Ice Blue `#9dd5fa`): "sempre que eu pedir um design na plataforma faça com base nela [...]
conserte a agenda de audiencias, pois eu selecionei audiencia para 10h mas alguns outros horários foi cobrido, não
permitindo que eu selecione outras audiencias, bom colocar horario de inicio e previsão de termino para ficar somente o
local do horario reservado na agenda, além disso, a parte do caco não quero daquela maneira arredondada, quero a
propria logo dele de forma animada no local devido da preparação, coloque a opção de baixar em pdf ou word o
resultado. refaça o design deixando mais profissional com diferentes tonalidades da paleta de forma que tudo faça sentido".

## Comportamento esperado

1. **Início e previsão de término:** a audiência ganha `dataHoraFim` (opcional). Nova audiência e edição têm "Início" e
   "Término previsto" (o término já vem preenchido com início + 1 h e acompanha quando o início muda). Término antes
   do início ou mais de 12 h depois é 422 com o motivo perto do campo.
2. **Bloco só no horário reservado:** na semana, o cartão ocupa exatamente de início a término (sem término, 1 h); o
   texto que não cabe é cortado com reticências, nunca transborda para outras horas. Audiências que se sobrepõem ficam
   lado a lado na coluna do dia. Os horários livres continuam clicáveis (abrem Nova audiência), inclusive os que ficam
   entre e ao lado de audiências.
3. **Caco com a própria logo:** no lugar do selo redondo, a logo oficial (`/caco.webp`) animada onde a preparação
   acontece (no bloco e na gaveta): respira e flutua enquanto prepara, com as frases de andamento; parada quando ocioso;
   sem animação com `prefers-reduced-motion`.
4. **Baixar o resultado:** "Baixar PDF" e "Baixar Word" visíveis no topo do resultado (e repetidos no fim), em todo
   lugar onde o Caco entrega (bloco, gaveta, página da audiência).
5. **Design com a paleta:** todo o setor de audiências (painel, gráficos, agenda, gaveta, Caco, Nova audiência) refeito
   com os cinco azuis da paleta conforme os papéis de `.claude/rules/telas.md` ("Paleta da plataforma"), claro e escuro.

## Dados

`audiencias.data_hora_fim timestamptz NULL`, `CHECK (data_hora_fim IS NULL OR (data_hora_fim > data_hora AND
data_hora_fim <= data_hora + interval '12 hours'))`. Migration nova.

## API

`dataHoraFim` em `AudienciaDaLista` (e no detalhe), `criarAudiencia` e `editarAudiencia` (null limpa). 422 fora da regra.

## Agente integrado

**Embedded AI Agent**, o mesmo Caco das specs 079 e 080; nada novo para o agente.
