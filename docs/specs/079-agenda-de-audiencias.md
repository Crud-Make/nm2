# 079 — Agenda de audiências

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); os `A DEFINIR` seguem a proposta padrão

## Definição do dono

Thiago, 16/12/2026: "quero mexer na parte as audiencias, quero que faça uma agenda especifica para essa area,
personalizada só para audiencias, então vai ter a data, link da audiencia, um botção para clicar e ele ja da um
panorama do processo, fazer as perguntas para testemunhas e houver, se ele já tiver acesso ao processo já faz
automatico, senão vai ter o esáço para colocar o processo e o comando e ele faz e entrega em pdf ou word, quero um
desgn super profsisonal, com cores profisisnais, tons de azul bonitos e charmosos".

- **Quem usa:** o advogado que vai à audiência e a equipe do Jurídico que prepara.
- **Por quê:** preparar audiência é ler o processo e montar perguntas na véspera; hoje isso fica espalhado em abas.
- **A ideia:** uma agenda só de audiências: a semana com cada audiência num cartão (data, hora, cliente, tipo, link
  da sala). Um clique abre o painel da audiência com "Panorama do processo" e "Perguntas para as testemunhas", que a
  IA faz na hora; o resultado sai em PDF ou Word.
- **O que a pessoa vê:** em `/audiencias`, a nova vista "Agenda" (padrão), em tons de azul, ao lado de "Lista" e "Mês".

## Problema

A IA de preparo (spec 055, parte B) só lê o que o escritório registrou no processo. Audiência sem processo ligado, ou
com processo sem movimentação registrada, recebe um preparo vazio ("[verificar nos autos]"). Não há onde colar o
processo nem dar uma instrução própria, e o resultado não sai em arquivo para levar à sala.

## Comportamento esperado

Agenda (front, `features/audiencias`):

1. **Dado** audiências na semana, **quando** a pessoa abre `/audiencias`, **então** vê a vista "Agenda": a semana de
   segunda a domingo, um cartão por audiência com hora (24 h), cliente, tipo, número do processo, modalidade e o
   semáforo de preparo; setas para semana anterior e seguinte e "Hoje". Hoje fica destacado.
2. **Dado** audiência com `link`, **então** o cartão e o painel mostram "Entrar na sala", que abre o link em outra aba.
   Sem link e com `local`, mostram o local.
3. **Dado** um cartão, **quando** a pessoa clica, **então** abre o painel da audiência ao lado (gaveta) com os dados,
   as testemunhas e os botões "Panorama do processo" e "Perguntas para as testemunhas", e o link "Abrir audiência"
   para a página completa.
4. **Dado** audiência com processo ligado, **quando** a pessoa clica num dos botões, **então** a IA gera na hora com o
   que o escritório tem do processo (automático, como a spec 055).
5. **Dado** audiência sem processo ligado, **então** o painel abre o campo "Processo" já visível: colar o texto ou
   escolher um PDF (o texto é extraído no navegador) e um campo "O que a IA deve fazer" (comando). Com processo ligado,
   o mesmo campo fica atrás de "Colar trecho do processo" para completar o que falta.
6. **Dado** um comando escrito, **quando** a pessoa clica "Gerar", **então** a IA segue o comando (modo `livre`) usando
   a audiência, o processo e o texto colado.
7. **Dado** um resultado, **então** aparecem "Baixar PDF" e "Baixar Word"; o arquivo leva título, cliente, processo,
   data e hora da audiência, os parágrafos, os blocos com itens e o aviso, e no rodapé "Rascunho preparado com apoio
   do sistema — revisar antes de usar".
8. **Dado** nenhuma audiência na semana, **então** a frase "Nenhuma audiência nesta semana" com a próxima audiência
   (se houver) e o botão para ir até ela.

Servidor (`api/internal/audiencia`, rota existente `POST /v1/audiencias/{id}/preparo-ia`):

9. **Dado** `textoDoProcesso` no corpo, **então** o contexto da IA leva o texto como "Trecho do processo enviado pela
   equipe", marcado como material de consulta (regra 7 do preparo), cortado em 100.000 caracteres.
10. **Dado** `modo: livre` com `comando` de 3 a 2.000 caracteres, **então** a IA segue o comando com as mesmas regras
    absolutas e o mesmo formato JSON; `livre` sem comando é 422 sem chamar a IA.
11. **Dado** `comando` com modo `resumo` ou `perguntas`, **então** o comando entra como pedido extra da equipe.
12. **Dado** corpo acima de 131.072 bytes, **então** 413; texto acima de 100.000 caracteres é 422.
13. Audiência de outro escritório: 404 antes de ler o corpo (como hoje).

Cenários de falha: os mesmos da spec 055 (sem chave, teto, chave recusada, limite, timeout de 60 s, JSON fora do
formato), cada um com o aviso e "Tentar de novo" no painel. PDF escaneado sem texto: "Este PDF não tem texto
selecionável. Cole o texto do processo." Nada é gravado: cada clique é uma chamada nova.

## Fora do escopo

- Ler os autos no tribunal (PJe, e-SAJ) sozinho: depende de integração com o tribunal.
- Guardar o preparo gerado na audiência: continua rascunho (spec 055).
- OCR de PDF escaneado.

## Dados

Nenhuma tabela nova. A agenda usa `GET /v1/audiencias` com `de`/`ate` da semana.

## API

`POST /v1/audiencias/{id}/preparo-ia` (já existe): o corpo ganha `textoDoProcesso` (até 100.000) e `comando`
(até 2.000); `modo` ganha `livre`; `x-limites.corpo-max` vai de 256 para 131072. Compatível: os campos novos são opcionais.

## Agente integrado

**Embedded AI Agent** (como a spec 055): o agente de preparo está embutido no painel da audiência e roda no clique.
Ferramentas: nenhuma nova (`x-agente: nao` mantido, motivo da spec 055); o preparo é rascunho e a palavra final é do
advogado. Não pode gravar nada, citar jurisprudência nem inventar fato. Teste: `ia_preparo_test.go` com o assistente
falso cobre texto colado, modo livre e o 422 sem comando.

## Valor e medição

Elimina o trabalho de ler o processo e montar as perguntas na mão na véspera, e de copiar o resultado para um
documento. Medida: preparos gerados por audiência da semana.
