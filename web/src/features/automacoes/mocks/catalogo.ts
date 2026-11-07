import type { Catalogo } from "../api/catalogo";

// só o modo mock e os testes: o catálogo de verdade vem dos registros do Go (GET /v1/automacoes/catalogo)

const CONVERSA = ["canal", "origem", "etiquetas"] as const;
const TAREFA = [
  "status",
  "grupo",
  "prioridade",
  "responsavel",
  "tag",
  "nome",
  "tipo",
  "criada_via",
  "prazo",
] as const;

const gatilho = (
  chave: Catalogo["gatilhos"][number]["chave"],
  rotulo: string,
  alvo: "conversa" | "tarefa",
  extra: Catalogo["gatilhos"][number]["condicoes"] = [],
) => ({ chave, rotulo, alvo, condicoes: [...(alvo === "conversa" ? CONVERSA : TAREFA), ...extra] });

const gatilhos: Catalogo["gatilhos"] = [
  gatilho("lead.recebido", "Lead novo", "conversa"),
  gatilho("mensagem.recebida", "Mensagem recebida", "conversa", ["texto_mensagem"]),
  gatilho("reuniao.marcada", "Reunião marcada", "conversa"),
  gatilho("reuniao.desmarcada", "Reunião desmarcada", "conversa"),
  gatilho("sem_resposta", "Sem resposta", "conversa"),
  gatilho("tarefa.criada", "Tarefa criada", "tarefa"),
  gatilho("tarefa.status_mudou", "Status mudou", "tarefa"),
  gatilho("tarefa.concluida", "Tarefa concluída", "tarefa"),
];

const ops = ["e", "nao_e", "contem"] as const;

const condicoes: Catalogo["condicoes"] = [
  { campo: "canal", rotulo: "Canal", alvo: "conversa", operadores: [...ops], valor: "texto" },
  { campo: "origem", rotulo: "Origem", alvo: "conversa", operadores: [...ops], valor: "texto" },
  { campo: "etiquetas", rotulo: "Etiquetas", alvo: "conversa", operadores: ["e"], valor: "texto" },
  {
    campo: "texto_mensagem",
    rotulo: "Texto da mensagem",
    alvo: "conversa",
    operadores: [...ops],
    valor: "texto",
  },
  {
    campo: "status",
    rotulo: "Status",
    alvo: "tarefa",
    operadores: ["e", "nao_e"],
    valor: "status",
  },
  {
    campo: "grupo",
    rotulo: "Grupo do status",
    alvo: "tarefa",
    operadores: ["e", "nao_e"],
    valor: "grupo",
  },
  {
    campo: "prioridade",
    rotulo: "Prioridade",
    alvo: "tarefa",
    operadores: ["e", "nao_e"],
    valor: "prioridade",
  },
  {
    campo: "responsavel",
    rotulo: "Responsável",
    alvo: "tarefa",
    operadores: ["e", "nao_e", "vazio"],
    valor: "pessoa",
  },
  { campo: "tag", rotulo: "Tag", alvo: "tarefa", operadores: ["e", "nao_e"], valor: "tag" },
  { campo: "nome", rotulo: "Nome", alvo: "tarefa", operadores: ["contem"], valor: "texto" },
  { campo: "tipo", rotulo: "Tipo", alvo: "tarefa", operadores: ["e", "nao_e"], valor: "tipo" },
  { campo: "criada_via", rotulo: "Criada por", alvo: "tarefa", operadores: ["e"], valor: "fonte" },
  {
    campo: "prazo",
    rotulo: "Prazo",
    alvo: "tarefa",
    operadores: ["vazio", "vencido", "proximos_dias"],
    valor: "numero",
  },
];

const campo = (nome: string, tipo: Catalogo["acoes"][number]["campos"][number]["tipo"]) => ({
  nome,
  tipo,
  obrigatorio: true,
});

const acoes: Catalogo["acoes"] = [
  {
    tipo: "mandar_mensagem",
    rotulo: "Mandar mensagem",
    alvo: "conversa",
    campos: [campo("texto", "texto"), campo("templateId", "template")],
  },
  {
    tipo: "por_etiqueta",
    rotulo: "Pôr etiqueta",
    alvo: "conversa",
    campos: [campo("etiquetas", "etiquetas")],
  },
  {
    tipo: "deixar_nota",
    rotulo: "Deixar nota",
    alvo: "conversa",
    campos: [campo("nota", "texto")],
  },
  {
    tipo: "passar_humano",
    rotulo: "Passar para humano",
    alvo: "conversa",
    campos: [campo("motivo", "texto")],
  },
  {
    tipo: "avisar_sistema",
    rotulo: "Avisar outro sistema",
    alvo: "ambos",
    campos: [campo("destinoId", "destino")],
  },
  {
    tipo: "mudar_status",
    rotulo: "Mudar status",
    alvo: "tarefa",
    campos: [campo("statusId", "status")],
  },
  {
    tipo: "definir_responsavel",
    rotulo: "Definir responsável",
    alvo: "tarefa",
    campos: [campo("modo", "modo"), { nome: "usuarioIds", tipo: "pessoas", obrigatorio: false }],
  },
  {
    tipo: "definir_prioridade",
    rotulo: "Definir prioridade",
    alvo: "tarefa",
    campos: [campo("prioridade", "prioridade")],
  },
  { tipo: "comentar", rotulo: "Comentar", alvo: "tarefa", campos: [campo("texto", "texto")] },
  {
    tipo: "mover_lista",
    rotulo: "Mover para outra lista",
    alvo: "tarefa",
    campos: [campo("listaId", "lista")],
  },
  { tipo: "por_tag", rotulo: "Pôr tag", alvo: "tarefa", campos: [campo("tagId", "tag")] },
];

const fontes: Catalogo["fontes"] = [
  { chave: "pessoa", rotulo: "Pessoa", padrao: true },
  { chave: "agente", rotulo: "Agente", padrao: true },
  { chave: "formulario", rotulo: "Formulário", padrao: true },
  { chave: "importacao", rotulo: "Importação", padrao: false },
  { chave: "api", rotulo: "API", padrao: true },
  { chave: "recorrencia", rotulo: "Recorrência", padrao: true },
  { chave: "sistema", rotulo: "Sistema", padrao: false },
];

export const catalogoDeExemplo: Catalogo = { gatilhos, condicoes, acoes, fontes };
