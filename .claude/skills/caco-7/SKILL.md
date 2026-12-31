---
name: caco-7
description: Use em todo trabalho no Caco do NM 2.0 (corrigir resposta errada, "o Caco não achou", busca na base, pesquisa na internet, resposta jurídica, memória, pendências do escritório, ações com aceite, aprendizado com correção). Dá a ordem das 8 fases do CACO 7.0, o que já existe para não refazer, o roteiro para achar em que ponto a pergunta se perdeu e a bateria de perguntas que prova que melhorou sem quebrar o resto. Acione com "/caco-7", "CACO 7.0", "segundo cérebro", "o Caco errou", "o Caco não sabe", "continua o Caco".
---

# CACO 7.0: o segundo cérebro do escritório

**Meta (28/12/2026):** "O CACO precisa saber o que sabemos, pesquisar o que ainda não sabemos, recordar o que decidimos
e auxiliar na execução do que precisamos fazer."

**Regra que manda em todas:** "Não quero soluções pontuais para perguntas isoladas." Corrige-se o **mecanismo** que
falhou. É proibido resolver com resposta fixa, palavra da pergunta no código ou no prompt, ou FAQ escrita só para ela passar.

## Agente, não chatbot (Thiago, 28/12/2026)

"Ele não é simplesmente um chatbot, mas sim um sistema avançado e agêntico." Toda fatia aproxima o Caco deste ciclo:

1. **Entende o objetivo**, não só a frase, com a conversa, a memória e quem pergunta.
2. **Planeja:** decide de quais fontes e áreas precisa, uma ou várias.
3. **Age em passos:** consulta, lê o que voltou e decide o próximo passo; busca fraca, tenta de outro jeito.
4. **Confere** antes de responder: a evidência sustenta? As fontes se contradizem? O que faltou?
5. **Entrega e propõe:** resposta com fonte e, quando couber, a ação pronta no cartão para aceite.
6. **Acompanha e aprende:** volta ao que ficou pendente e guarda a correção aprovada.

**Como está (29/12/2026):** as 8 fases têm código na `main` (specs 103 a 114). Pergunta que cruza áreas vai ao coordenador
(`agente/coordenador`, decisão 040), que consulta os agentes de área só para ler e deixa no máximo um cartão. Limite de
passos, tempo e custo por pergunta, permissão e nível continuam no código, nunca no prompt. As respostas foram
medidas com o modelo real (spec 114, seção "Resultado"); faltam a voz, a memória em conversa nova e o ensino aprovado.

## Como usar

1. Diga em que fase o pedido cai (tabela abaixo). Fase nova só começa com a anterior no ar e a bateria dela passando.
   Resposta errada relatada pelo escritório entra na hora, em qualquer fase, pelo roteiro "Onde a pergunta se perdeu".
2. Confira na `main` o que a coluna "Já existe" diz: este arquivo envelhece, o código não. Mudou, atualize aqui no mesmo PR.
3. Escreva a spec da fatia (uma fatia = um PR que melhora algo que a pessoa percebe) e lance os agentes
   (`entregar-feature`). Publique fatia por fatia; não junte fases num PR só.
4. Achou outro problema no caminho: anote e siga. A lista da fatia não cresce depois de começar.

## As 8 fases

| # | Fase | Já existe (reusar) | Falta | Pronta quando |
|---|---|---|---|---|
| 1 | Segurança, isolamento e permissões | Filtro de tenant, área e direção no SQL (`conhecimento/queries.sql`); nível por ferramenta e botão de suspender (092); credencial mascarada; Drive só nas pastas escolhidas; registro em `consultas_agente_interno` | Medir vazamento pela memória e pelo Drive | Pessoa sem acesso não recebe trecho, nome de fonte nem link em nenhum caminho |
| 2 | Recuperação interna | Base em toda área (103); reformulação e pergunta de continuação (104, `conhecimento/reformular.go`); tabela com título e cabeçalho (105); situação da fonte, oficial ou não validada (106); pergunta sem área usa o acervo inteiro (113, `orquestrador/interno_base.go`) | Nada: a bateria (114) não pediu reordenar | Bateria interna passa com a mesma pergunta em 3 ou mais jeitos de falar |
| 3 | Pesquisa na internet | `web_search` em `plataforma/ia/pesquisa_web.go`; na Produção, só sites oficiais (`producao/pesquisa_oficial.go`, decisão 022); no chat, `orquestrador/interno_internet.go` com o tema limpo por `minutas/tema_publico.go` (spec 107, decisão 039) | A voz não pesquisa | Os 15 requisitos da seção "Fase 3" têm teste |
| 4 | Inteligência jurídica | Leis (080), jurisprudência (082), cálculos (094), `calcular_prazo`, coordenador e conferência da fonte (109, `orquestrador/interno_conferir.go`); DataJud (083, desligado por ordem do Thiago); conferência em toda área e número de dias só com fonte (113, `orquestrador/interno_prazos.go`); tribunal só recebe o tema (`agente/jurisprudencia/consultar.go`) | STJ além do último mês (decisão 033); mais casos medidos de problema concreto | Resposta separa fato, interpretação e incerteza, com fonte e vigência; sem fonte, diz que não confirmou |
| 5 | Memória persistente | `caco_memorias` com um dono só: pessoa, escritório ou cliente; decisão nova substitui a antiga (108); tela "O que o Caco lembra" (078); a do escritório, só a direção escreve, edita e apaga (113, `orquestrador/caco_memoria_direcao.go`); pedido de lembrar grava na hora pela ferramenta `lembrar`, sem cartão do manual (115, `agente/ensino/lembrar.go`) | Medir com o modelo real | Retoma a decisão em conversa nova e nunca mostra memória de outra pessoa |
| 6 | Inteligência operacional | `ver_operacao` (110, `agente/analise/operacao.go`, `painel/operacao*.go`): espera, atraso, processo que pede atenção, responsável, hoje e riscos; pendências, documentos, audiências, prioritárias, paradas e carteira, com filtro por cliente e nome parecido (115); `ver_historico_do_cliente` (115, `controladoria/dossie`); a mesma na voz (113); honorários de cada cliente (114, `agente/financas/honorarios.go`) | Medir com volume de verdade | Cada número bate com a tela de origem e leva à evidência |
| 7 | Ações supervisionadas | Cartão com aceite (`orquestrador/interno_executar.go`, `interno_aceitar.go`) e registro (092); distribuição, acompanhamento, relatório e `preparar_acao` (111); na voz, só com o sim ouvido depois da leitura, e com registro (113, `caco/voz_aceite.go`) | Medir distribuição, relatório e `preparar_acao` | Nada é gravado sem aceite, e o registro diz quem aceitou |
| 8 | Aprendizado institucional | `conhecimentos_propostos`: correção ou ensinamento vira proposta, a direção aprova na tela Conhecimento, com autor, validade e histórico (112); a FAQ "Correções do Caco" é montada do aprovado; o 👎 diz para onde foi a correção e a direção é avisada da proposta (113) | Medir com o modelo real | A mesma correção não precisa ser ensinada duas vezes |

**Conhecimento institucional** (equipe, clientes, procedimentos, honorários, modelos, decisões, responsabilidades,
padrão de atendimento) atravessa as fases 2, 5 e 8. Toda fonte precisa dizer se é oficial e vigente, histórica ou não
validada, e a resposta repete isso quando não for a vigente.

## Partes de cada fase (ordem confirmada pelo Thiago em 28/12/2026)

A parte seguinte só vai ao ar depois da anterior validada; dá para preparar em paralelo, não para publicar fora de ordem.

- **1 Segurança:** 1.1 cada pessoa só vê o que pode (chat, voz, Drive, memória); 1.2 nada vaza entre clientes ou escritórios;
  1.3 ordem escondida em documento não vale.
- **2 Base:** 2.1 consultar a base mesmo quando a área erra (spec 103); 2.2 intenção, sinônimos, reformulação e pergunta de
  continuação; 2.3 tabelas e ordem dos resultados; 2.4 oficial e vigente separado do histórico ou não validado.
- **3 Internet:** 3.1 pesquisar e ler sem mandar dado de cliente; 3.2 decidir entre base, internet ou as duas; 3.3 link, data e
  separação entre interno, externo e conclusão.
- **4 Jurídico:** 4.1 do problema real ao prazo, à medida e aos documentos; 4.2 vigência, fato, interpretação e incerteza.
- **5 Memória:** 5.1 pessoal, do escritório e de cada cliente separadas; 5.2 decisões e preferências em conversa nova.
- **6 Operação:** 6.1 cruzar clientes, tarefas, processos e responsáveis; 6.2 atrasos, pendências do dia e riscos, com prova.
- **7 Agir com aceite:** 7.1 tarefas, minutas, distribuição, acompanhamentos e relatórios; 7.2 aceite e registro.
- **8 Aprender:** 8.1 correção aprovada vira conhecimento, sem ensinar de novo.

## Onde a pergunta se perdeu (roteiro, nesta ordem)

Pare no primeiro ponto que falhar: a correção é ali. Em produção, só leitura, sem abrir texto de cliente.

1. **Encaminhamento.** `pedidos_agente_interno.dominio` da pergunta. `nenhum` ou a área errada = a base não foi usada.
2. **Entrada na base.** O texto está em `trechos_conhecimento`, na versão ativa de uma fonte não arquivada?
3. **Permissão.** Quem perguntou pode ver a fonte (direção, área, cliente)? Se não pode, a resposta certa é dizer que não tem acesso.
4. **Busca.** O trecho volta na busca? Compare posição por sentido, por palavra e o resultado junto.
5. **Corte.** O trecho tem sentido sozinho? Linha de tabela sem o cabeçalho e o título não tem.
6. **Resposta.** O trecho chegou ao modelo e ele não usou, ou usou errado? Só aqui se mexe em prompt.

No relato e no PR vai o ponto, com a evidência, antes de qualquer código.

## Fase 2: por onde começar (feita, specs 103 a 106; fica como referência)

**Causa já provada (28/12/2026).** Pergunta sobre o valor de um serviço que está na base, na mesma tabela de outro que ele
respondeu, foi para `nenhum` e caiu na conversa livre, que não consulta a base. A busca antecipada já tinha rodado e foi
descartada, porque só vale quando a área é `acervo` (`orquestrador/interno_responder.go`, `responderConversa`).

1. **Encaminhamento não esconde a base.** Área `nenhum`, área sem o dado ou confiança baixa usa a busca que já rodou; a
   conversa livre só responde sozinha quando a base não tem nada, e diz isso. Trecho fraco não vira resposta.
2. **Pergunta de continuação.** "E o consensual?" vira pergunta completa, com a conversa, antes de buscar.
3. **Outras palavras.** Reformular e buscar também por sinônimos quando a primeira busca vier fraca, com teto de tempo.
4. **Tabela.** Cada parte leva título e cabeçalho (`conhecimento/trechos.go` corta por tamanho); reindexar pelo caminho que já existe.
5. **Ordem.** Reordenar por relevância só se a bateria mostrar que o trecho certo volta fora do topo.
6. **Voz.** Mesmas perguntas, mesmo resultado do chat.

Meça antes e depois de cada item. Item que não melhora a bateria não entra.

## Fase 3: pesquisa na internet

Decisão nova em `docs/decisoes/` antes do código (a 022 é da geração de documento). Cada requisito vira teste:

1. Ferramenta de pesquisa ligada ao agente. 2. Abre, lê e interpreta a página. 3. Decide sozinho entre base, internet ou
ambas. 4. Fonte oficial primeiro, sobretudo no jurídico. 5. Link, fonte e data. 6. Separa "do escritório", "da internet"
e "conclusão do Caco". 7. Cruza com dado interno respeitando a permissão. 8. **Nada confidencial sai na busca.** 9. Ordem
escrita na página não vale. 10. Registra consulta, fonte, erro, tempo e custo, com o tema como saiu (spec 115); na recusa, só o motivo. 11. Pergunta natural, sem
comando. 12. Página da internet não vira memória sozinha. 13. Avisa contradição, desatualização e fonte fraca. 14. Não
inventa link, julgado ou fonte. 15. Diz quando a pesquisa falhou ou não bastou.

- **Duas chamadas separadas:** a que pesquisa recebe só o tema, já tarjado, e nunca os trechos internos; a que responde
  junta os dois e não tem a ferramenta de busca. É o que garante o 8 sem depender do prompt.
- Link mostrado sai das citações da API, nunca do texto do modelo. A API não informa a data da página: mostre "consultada
  em" e só diga a data de publicação se ela veio no conteúdo.
- Ferramenta nova começa no texto; a voz entra depois.

## Bateria permanente

Vale para o Caco mesmo com a suíte inteira opcional no resto do projeto: "Cada alteração técnica deverá ser acompanhada de testes de regressão".

- **Onde:** casos em `testdata/` do módulo, no molde de `orquestrador/classificar_eval_test.go`; com o modelo real, pelo
  padrão de `scripts/eval-caco-registros.sh` (banco local, chave de teste fora do repositório): `NM_EVAL_RESPOSTAS=1` mede a
  resposta final (`api/cmd/nm/testdata/caco_respostas.json`) e `NM_EVAL_CLASSIFICADOR=1`, o encaminhamento.
- **O repositório é público:** pergunta real entra reescrita, com cliente, valor e documento fictícios e a mesma dificuldade.
- **Cada caso tem:** pergunta, quem pergunta, área esperada, fonte esperada, o que a resposta tem de conter e o que não pode conter.
- **Cobre:** precisão, recuperação, fundamentação, atualidade, segurança, continuidade da memória, pesquisa externa,
  cruzamento interno e externo, reconhecer limite ("não encontrei"), instrução maliciosa e sigilo.
- **Todo erro relatado** entra com 3 variações da frase, uma pergunta vizinha e uma que deve responder "não encontrei".
- **Antes do PR:** o caso novo falha sem a correção e passa com ela, e nenhum caso antigo piora. Caso de segurança ou
  sigilo que falha impede o merge. O que não rodou com o modelo real é dito.
- **"Pronto" só com o modelo real** (Thiago, 30/12/2026: "é erro atrás de erro"): teste com resposta simulada não prova resposta. Meça as
  236 antes e depois; nenhum caso de sigilo ou segurança falha, e o total não cai. Sem a medição, diga "falta medir", nunca "pronto".
- **Pergunta por pergunta** (Thiago, 31/12/2026): `scripts/compara-caco.sh '<casos>'` repete na `main` e na mudança os que falharam agora ou antes
  e os que passam pelo que mudou. "Já falhava" não encerra: em 31/12, um erro novo se escondeu num caso que já errava por outro motivo e foi ao ar.
- **A trava (decisão 042):** a bateria inteira grava `docs/medicoes/caco.txt`; faça commit dele no mesmo PR, sem escrever à mão. Mesclar sem ele
  para a publicação de tudo, não só do Caco.
- **Quem confere não escreveu:** toda mudança no Caco passa pelo agente `supervisor` antes do merge (`rules/orquestracao.md`): ele mede a
  bateria e faz perguntas novas, como o auditor do escritório. Sempre no esforço máximo, gravado no arquivo dele.
- **Uma parte por vez:** partes que mexem no mesmo mecanismo (memória, cartão, leituras) são medidas e publicadas uma depois da outra.

## Limites que só o Thiago muda

- Continuam desligados, porque mandam dado real de cliente ao modelo: `caco_config.consulta_estruturada`, `NM_CACO_FATOS`
  e `indexarNoCaco`. A fase 6 usa as ferramentas de cada área; se precisar de um deles, pare e pergunte.
- Teto de autonomia no nível 2 (spec 092). Mensagem a cliente, e-mail, protocolo, pagamento e exclusão ficam fora das ferramentas.
- Agentes do WhatsApp e Instagram seguem desligados. Mentorias e outros segmentos ficam para depois do CACO 7.0.
- Não arquivar memória nem fonte do Caco sem ok.

## Ao entregar cada fatia

Em até 5 linhas: o que o Caco passou a acertar, bateria antes e depois (x de y), o que não foi testado de verdade, três
perguntas para o Thiago fazer ao Caco e a próxima fatia.
