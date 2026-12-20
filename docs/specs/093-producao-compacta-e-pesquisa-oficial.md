# 093 — Produção Jurídica numa tela só, IA consultando os sites oficiais e laranja pastel

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido (Thiago, 20/12/2026):** "nessa parte da produção jurídica, perceba que está tudo muito grande, eu quero que você diminua. Retire esse negócio de rolar, aí tente deixar tudo numa tela só para não precisar rolar para lugar nenhum. Deixe mais pequenas coisas, mas continue deixando tudo muito simétrico, tudo muito bem organizado [...] conectar a inteligência artificial na web. Então, toda vez que perguntar alguma coisa, ele vai consultar na web, nos sites oficiais dos tribunais, da própria Constituição Federal, os códigos, diretamente na web, para não precisar estar alimentando a plataforma. Além disso, você pode misturar na plataforma inteira também tons de laranja, pastel, em algumas situações mais específicas."

## Problema
A tela da Produção Jurídica (spec 090) mede ~940 px de altura num notebook de 1366×768 (medido com Playwright em 20/12): o advogado rola para ver as produções recentes e os atalhos, e as abas rolam na horizontal. A IA responde de memória ou só com a legislação carregada no banco; para citar lei atualizada ou entendimento de tribunal, alguém precisa alimentar a plataforma na mão.

## Escopo

### A. Tela compacta, sem rolagem (front)
1. Em 1366×768 (área útil ~1366×680 sem o navegador), a tela inteira cabe sem rolagem vertical; em 1280×720 também. Abaixo de 1024 px de largura pode rolar (celular).
2. Abas: as cinco categorias numa grade de cinco colunas iguais, sem rolagem horizontal (`overflow-x` sai).
3. Medidas (padrão proposto): cabeçalho com selo ~40 px, título 20 px, subtítulo 13 px; abas 36 px de altura, texto 13 px; cartão do Caco com padding 16 px, título 18 px, campo de texto de 3 linhas, controles de 32–36 px; coluna de vantagens com ícones de 32 px; "Também nesta aba" numa linha.
4. Embaixo, duas colunas de alturas iguais: produções recentes (as 5 mais recentes, "Ver todas" abre a lista inteira como já existe) e atalhos rápidos (grade 3×2, botões de ~64 px).
5. Espaços múltiplos de 4 px; bordas e alinhamentos simétricos; nada some — só diminui.

### B. IA consultando os sites oficiais (back)
6. As três chamadas de IA da Produção Jurídica buscam na web antes de responder: conversa jurídica (`perguntarIaJuridica`), Fundamentação (`perguntarLegislacao`) e redação pelo Caco (`redigirDocumentoProducao`).
7. A busca só roda nos sites oficiais (`allowed_domains`, subdomínios entram): planalto.gov.br (Constituição, códigos e leis), stf.jus.br, stj.jus.br, tst.jus.br, tse.jus.br, stm.jus.br, trf1 a trf6, os 27 TJs, os 24 TRTs, cnj.jus.br, senado.leg.br, camara.leg.br e lexml.gov.br. A lista mora em `plataforma/ia` (`ia.DominiosOficiais`) e a de `minutas/jurisprudencia.go` passa a usá-la para os tribunais.
8. Até 5 buscas por pergunta (`ia.MaxBuscasWeb`); o custo das buscas entra no teto do mês (spec 023), como já acontece com `Uso.CustoCentavos`.
9. Nada de dado do cliente na busca: pergunta, histórico e anexo vão tarjados (decisão 019) e a instrução manda buscar só por tema jurídico. A resposta volta com os dados reais (`Devolver`).
10. Regra nova da instrução: lei, súmula ou julgado só entra se veio da busca nos sites oficiais ou do anexo, com a fonte; o que vier de memória sai marcado `[CONFERIR: tema]`. Some a proibição absoluta de citar jurisprudência: agora pode, com fonte oficial.
11. A resposta traz `fontes` (schema `FonteWeb`, até 20, sem repetir URL, na ordem do texto). A tela mostra "Fontes oficiais consultadas" com o título e o link de cada uma (abre em aba nova).
12. Fundamentação: os artigos do banco continuam entrando; sem artigo no banco, em vez do "não encontrei" a IA busca nos sites oficiais e responde com as fontes. Sem chave ou teto estourado, o comportamento de hoje (spec 034) não muda.

### C. Laranja pastel (front + telas.md)
13. Tokens novos em `estilos.css` (claro e escuro): `--quente-suave` (fundo pêssego), `--quente` (linha e ícone) e `--quente-texto` (texto sobre o fundo suave), com papel fixo em `telas.md`: **destaque quente**, para o que é fonte externa oficial, atalho e sugestão — nunca para erro, atenção ou ação primária (continua o azul).
14. Onde entra nesta entrega: chips de "Fontes oficiais consultadas" (Produção Jurídica e as fontes da web da MinutoNM), ícones dos atalhos rápidos e a coluna de vantagens do Caco.

### D. Pedir ajuste do documento ao Caco (pedido do Thiago, 20/12/2026)
"adicione um local para eu pedir para ele alterar alguma coisa. Caso eu perceba alguma coisa de errada na petição [...] um espaçozinho para eu pedir para ela editar [...] o que ela fez."
15. No editor do documento da Produção Jurídica, um campo fixo "Pedir ajuste ao Caco" (uma linha que cresce até 4, botão "Ajustar documento"), sempre visível, sem precisar selecionar trecho (o "Reescrever com o Caco" do trecho continua).
16. `POST /v1/documentos-producao/{id}/ajustar {instrucao}`: o Caco lê o documento gravado (tarjado), aplica só o que foi pedido, mantém o resto igual e devolve o documento inteiro + uma frase do que mudou + fontes. Nada é gravado.
17. A tela mostra a proposta no lugar do texto, com o resumo e as fontes, e dois botões: "Aplicar ajuste" (grava pelo salvar de hoje, com a `versao` devolvida; 409 = "O documento mudou enquanto o Caco ajustava; peça de novo") e "Descartar". Edição não salva no editor: antes de pedir, salva (ou o botão fica desligado com "Salve antes de pedir ajuste").
18. Instrução vazia: 422 sem chamar a IA. Documento de outro escritório: 404 antes de chamar a IA. Sem chave/teto: mesmas respostas do reescrever trecho (402/503). Prazo 120 s (504).
19. A MinutoNM já tem o chat do documento que propõe alterações (spec 056, item 22); nada muda lá.

## Cenários de falha
- **Pesquisa web desligada na conta** (`ia.ErrPesquisaWebDesligada`, 400 da Anthropic): refaz o mesmo pedido sem a busca, responde, `fontes: []` e `pesquisaWebIndisponivel: true`; a tela diz "Não consegui consultar os sites oficiais agora; a resposta veio sem consulta."
- **Busca falhou no meio** (`BuscaFalhou`): segue com o que voltou; sem nenhuma citação, `pesquisaWebIndisponivel: true`.
- **Timeout:** a conversa jurídica sobe o prazo de 30 s para 60 s (as buscas levam tempo); a redação continua em 120 s.
- **Sem chave / teto:** igual a hoje (503 com motivo / `motivoIA`).

## Fora do escopo
- Histórico de pedidos de ajuste (cada pedido é avulso; a versão do documento já guarda o antes).
- Gravar as fontes no documento redigido (a redação devolve `fontes` na hora; não vira coluna).
- Busca web nas outras telas além da Produção Jurídica e da MinutoNM que já tinha.
- Trocar as cores de telas que não foram citadas no item 14.

## Dados
Nenhuma tabela nova.

## API
Rota nova `ajustarDocumentoProducao` (parte D, sessão, atendente, 20/min, corpo 8 KB, 120 s, `x-externos: [anthropic]`). Campos novos, opcionais na compatibilidade: `fontes` e `pesquisaWebIndisponivel` na resposta de `perguntarIaJuridica`; `fontes` em `RespostaLegislacao` e em `DocumentoProducao` (só na resposta da redação). Mesmos `x-auth`, `x-papel`, `x-tenant`, `x-limites` e `x-externos: [anthropic]` (a busca é ferramenta de servidor da Anthropic, decisão 022).

## Agente integrado
- **Tipo:** Embedded AI Agent (o Caco e a conversa jurídica da tela).
- **Ferramentas:** a ferramenta de servidor `web_search` da Anthropic, restrita a `ia.DominiosOficiais`; nenhuma ferramenta `x-agente` nova.
- **Não pode:** buscar fora dos domínios oficiais, mandar dado do cliente para a busca, citar julgado sem a fonte que a busca devolveu.
- **Teste que prova:** com o modelo falso (`iateste`), o pedido sai com `PesquisaWeb: true` e `DominiosWeb == ia.DominiosOficiais`, a pergunta sai tarjada, as citações viram `fontes` sem repetir URL, e `ErrPesquisaWebDesligada` refaz sem a busca com `pesquisaWebIndisponivel: true`.

## Valor e medição
Elimina o trabalho manual de carregar norma e procurar jurisprudência para a IA: a resposta já vem com o link oficial. Mede-se pelas fontes por resposta no log (`fontes`, `buscas_web`).

## Decisões A DEFINIR (seguiram a proposta padrão)
- Busca sempre ligada nas três chamadas, sem botão de liga/desliga.
- Lista de domínios do item 7.
- Prazo da conversa jurídica 60 s.
- Laranja: `#fff1e6` / `#f4a261` / `#8a3b0f` no claro; `rgb(244 162 97 / 0.14)` / `#f4a261` / `#ffc79a` no escuro.
