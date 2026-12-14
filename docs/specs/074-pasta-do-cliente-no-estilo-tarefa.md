# 074 — Pasta do cliente no estilo de tarefa, com a conversa da equipe em destaque

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Depende de:** [071](071-controladoria-pasta-igual-nm-one.md) (PR #482), que já monta a conversa da equipe na pasta.

## Definição do dono

- **Quem usa:** a equipe do escritório, no dia a dia.
- **Por quê:** "nessa parte da controladoria eu queria que você organizasse melhor, deixe visualmente mais bonito e
  profissional, para no dia a dia a equipe saber exatamente como proceder" (Thiago, 14/12/2026).
- **A ideia:** "assim que clicar no nome do cliente vai aparecer [a tela da referência] com o título, parte de descrição,
  status, parte dos anexos com opção de nomear cada documento, podendo ser manual e já pode ter opções prontas para
  selecionar como identidade, comprovante de endereço, documento médico, documento rural, documento comprobatório,
  prints etc. Deixe o design mais profissional e mais personalizado para cada cliente, com opções de cores etc."
  "Quero que tenha principalmente essa parte do chat para a equipe se comunicar, onde eu posso marcar o @ de outra pessoa
  da equipe para fazer algo, com opção de áudio, texto, anexo etc."
- **Referência:** a tela de detalhe de tarefa de um gerenciador de tarefas (imagem enviada em 14/12): à esquerda título,
  propriedades em duas colunas, descrição e anexos; à direita os comentários com separador de dia, as mudanças de status
  intercaladas e a caixa de escrever.

## Comportamento esperado

### Lado esquerdo (a pasta)

1. **Dado** um clique no nome do cliente, **então** abre a pasta: no topo, um seletor pequeno com a área e o ícone da cor
   do cliente, e o **título grande** (o nome do cliente, editável ali mesmo).
2. **Faixa "Próximo passo"** logo abaixo do título (no lugar da faixa de IA da referência): diz em uma frase o que a
   equipe faz agora, com o botão da ação: "Completar documentação — faltam 4: RG, CPF…" (abre Anexos), "Iniciar Produção
   Jurídica" (barema 100%), "Protocolar" (pronto para protocolo), "Acompanhar o processo" (feito protocolo). Regra da
   próxima providência que a 031/067 já usa.
3. **Propriedades em duas colunas**, cada linha com ícone, rótulo cinza e valor clicável que edita ali mesmo:
   - esquerda: **Status** (pílula colorida com seta para o próximo status e o botão ✓ "concluir"), **Datas** (cadastro →
     prazo estimado), **Área**, **Etiquetas** (palavras-chave);
   - direita: **Responsáveis** (advogado e estagiário, com avatar), **Prioridade** (urgência), **Processo** (nº e
     sistema do 1º processo, link), **Cor** (paleta de 8 cores).
   Valor vazio aparece como "Vazio" em cinza, como na referência.
4. **Descrição:** "Adicione uma descrição" em área grande, gravando ao sair.
5. **Documentos** (anexos): lista com ícone do tipo, nome, tipo, quem enviou e quando; botões Anexar e Escanear.
   - Ao anexar (ou ao clicar em "Renomear"), o nome pode ser **digitado** ou **escolhido de uma lista pronta**: Identidade
     (RG/CNH), CPF, Comprovante de endereço, Documento médico, Documento rural, Documento comprobatório, Prints,
     Procuração, Contrato, Outro. Escolher da lista grava o `tipo` e usa o rótulo como nome; dá para completar o nome
     (ex.: "Documento médico — laudo ortopedia").
   - A lista pronta é a lista da plataforma `tipo_documento`, que o admin ajusta em Listas da plataforma.
   - O barema (checklist) continua acima dos documentos, com a barra de % e "faltam".
6. **Abaixo**, as abas que já existem (Processos, Agenda, Produção Jurídica, Financeiro, WhatsApp, MinutoNM, Dados
   pessoais) numa barra de abas discreta.
7. **Cor do cliente:** escolhida em "Cor", tinge o ícone do topo, o avatar e a pasta na lista da Controladoria (sem cor,
   vale a cor da área).

### Lado direito (a conversa da equipe, o centro da tela)

8. **Painel "Conversa"** fixo à direita, com cabeçalho "Conversa · criada em <data>", busca e contagem de pessoas:
   - mensagens agrupadas por dia com o separador "sexta-feira, 15 de maio";
   - **as mudanças da pasta intercaladas** em linha cinza pequena, com hora: "Você alterou o status de Falta documento
     para Em andamento", "Ana anexou Comprovante de endereço", "Pedro passou o responsável para Carlos"
     (`GET /v1/clientes/{id}/atividade`);
   - nome, avatar e hora em cada mensagem; @menções em destaque de cor.
9. **Caixa de escrever** embaixo, com: texto, **@ que abre a lista da equipe** enquanto digita (setas e Enter escolhem),
   anexo, **áudio** (gravar e mandar) e enviar. O chat interno já tem texto, anexo, áudio, resposta e reações; o que falta
   é a lista do @.
10. **Marcar alguém avisa só a pessoa:** quem é mencionado com @ vê no sino a seção **"Marcações para você"**
    ("Thiago te marcou na pasta de José: 'precisa do laudo até sexta'"), com contador; o clique abre a pasta (ou a
    conversa, fora da pasta) e marca como lida. Só quem foi marcado vê (`GET /v1/chat/mencoes`, a partir das não lidas
    do chat). Não vira aviso da Central, que é do escritório inteiro e mostraria o texto da conversa a todos.
    Na pasta, toda a equipe participa, então qualquer pessoa pode ser marcada.
11. **Celular / tela estreita:** a conversa vira o botão "Conversa" que abre por cima (como na 067).

### Visual

12. Tela clara e escura, cantos e espaçamentos iguais aos da referência, rótulos cinza, valores em peso normal, só a pílula
    de status e a cor do cliente com cor forte. Sem degradê nem vidro (`rules/telas.md`).

## Fora do escopo

- Estimativa de tempo, rastrear tempo e subtarefas da referência: não são do escritório.
- Aba "Publicação" e "E-mail" da caixa de escrever da referência: só comentário.

## Dados

- `clientes.cor text NULL CHECK (cor IN ('azul','verde','roxo','laranja','vermelho','rosa','amarelo','cinza'))`.
- `anexos_cliente.tipo text NULL` (chave da lista `tipo_documento`; o servidor recusa chave desligada ou desconhecida).
- Lista da plataforma `tipo_documento` com as opções padrão do cenário 5 (amplia o CHECK de `listas_opcoes.tipo`).
- Tabela nova `clientes_eventos` (dona: controladoria): `tenant_id, id uuidv7, cliente_id, tipo, de, para, autor_id,
  criado_em`; índice `(tenant_id, cliente_id, criado_em DESC)`. Gravada na mesma transação da mudança (PATCH do cliente
  e envio de anexo), nunca à parte.
- Marcações: nenhuma tabela nova; `chat_mensagens.mencionados` e `chat_participantes.ultima_leitura_em` já existem.

## API

- `PATCH /v1/clientes/{id}` aceita `cor`; `PastaCliente` e `ClienteDaCarteira` devolvem `cor`.
- `POST /v1/clientes/{id}/anexos` aceita `tipo`; `PATCH .../anexos/{anexoId}` aceita `nome` e `tipo`; `AnexoCliente.tipo`.
- `GET /v1/listas/tipo_documento`.
- `GET /v1/clientes/{id}/atividade` (novo): os eventos da pasta.
- `GET /v1/chat/mencoes` (novo): as marcações não lidas de quem está logado.

## Agente integrado

**Embedded AI Agent** que já existe no chat interno: na conversa da pasta, o `@agente` responde como no módulo chat
(spec 041). O agente não ganha ferramenta nova; trocar status, responsável e cor já passa por `PATCH /v1/clientes/{id}`.
Teste: mencionar uma pessoa na conversa da pasta gera o aviso para ela.

## Riscos

- Aviso de menção pode virar barulho: um aviso por mensagem, só para quem foi marcado.
- Volta atrás pelo revert do PR; as colunas novas são opcionais.

## Valor e medição

- **Trabalho manual que elimina:** combinar pelo WhatsApp pessoal quem faz o quê na pasta; procurar o que mudou.
- **Métrica principal:** mensagens com @ na conversa da pasta por semana e tempo até a resposta do marcado.
- **Linha de base:** primeira medição.
