import type { CampoEmVigor, TipoCampo } from "../../api/campos";
import type {
  ConfigFormulario,
  Formulario,
  NovoFormulario,
  Pergunta,
  TipoPergunta,
} from "../../api/formularios";
import { emOrdem } from "./paginas";

// o que o editor guarda até o "Salvar formulário"
export interface Rascunho {
  nome: string;
  descricao: string;
  perguntas: Pergunta[];
  config: ConfigFormulario;
}

export const CONFIG_PADRAO: ConfigFormulario = {
  responsavelIds: [],
  respostasNaDescricao: true,
  textoBotao: "Enviar",
  mensagemFinal: "Recebemos sua resposta.",
  permitirReenviar: false,
};

export const ROTULO_DO_TIPO: Record<TipoPergunta, string> = {
  texto_curto: "Texto curto",
  texto_longo: "Texto longo",
  data: "Data",
  escolha_unica: "Escolha única",
  varias_escolhas: "Várias escolhas",
  numero: "Número",
  email: "E-mail",
  telefone: "Telefone",
  informacao: "Bloco de informação",
  arquivo: "Arquivo",
  assinatura: "Assinatura",
  pessoas: "Pessoas da equipe",
};

export const TIPOS = Object.keys(ROTULO_DO_TIPO) as TipoPergunta[];

// os rótulos que o servidor aceita numa escolha que vai para a prioridade
export const OPCOES_DA_PRIORIDADE = ["Baixa", "Média", "Alta", "Urgente"];

export const ehEscolha = (tipo: TipoPergunta) =>
  tipo === "escolha_unica" || tipo === "varias_escolhas";

export function rascunhoDe(f: Formulario | NovoFormulario): Rascunho {
  return {
    nome: f.nome,
    descricao: f.descricao ?? "",
    perguntas: emOrdem(f.perguntas ?? []),
    config: f.config ?? CONFIG_PADRAO,
  };
}

// a imagem é do servidor (muda pela rota da capa, que a guarda no PATCH); a capa sem texto não vai
export function paraGravar(r: Rascunho) {
  const { capa, ...config } = r.config;
  const { titulo, subtitulo } = capa ?? {};
  const comTexto = (titulo ?? "") !== "" || (subtitulo ?? "") !== "";
  const gravar = comTexto ? { ...config, capa: { titulo, subtitulo } } : config;
  return { nome: r.nome.trim(), descricao: r.descricao, perguntas: r.perguntas, config: gravar };
}

// id curto e único no formulário (o contrato aceita letras, números, _ e -)
export function novoId(perguntas: readonly Pergunta[]): string {
  const usados = new Set(perguntas.map((p) => p.id));
  let n = perguntas.length + 1;
  while (usados.has(`p${n}`)) n += 1;
  return `p${n}`;
}

export function novaPergunta(
  tipo: TipoPergunta,
  perguntas: readonly Pergunta[],
  pagina: number,
): Pergunta {
  const base = {
    id: novoId(perguntas),
    tipo,
    titulo: ROTULO_DO_TIPO[tipo],
    obrigatoria: false,
    pagina,
  };
  return ehEscolha(tipo) ? { ...base, opcoes: ["Opção 1", "Opção 2"] } : base;
}

// os campos de cada tipo de pergunta que podem receber a resposta (mesma regra do servidor)
const CAMPO_COMPATIVEL: Record<TipoPergunta, readonly TipoCampo[]> = {
  texto_curto: ["texto", "telefone"],
  texto_longo: ["texto_longo", "texto"],
  numero: ["numero"],
  data: ["data"],
  escolha_unica: ["lista_suspensa"],
  varias_escolhas: ["etiquetas"],
  email: ["email", "texto"],
  telefone: ["telefone", "texto"],
  informacao: [],
  arquivo: ["arquivos"],
  assinatura: ["arquivos"],
  pessoas: ["pessoas"],
};

const DESTINO_FIXO = {
  nome: { rotulo: "Nome da tarefa", tipos: ["texto_curto"] },
  descricao: { rotulo: "Descrição da tarefa", tipos: ["texto_curto", "texto_longo"] },
  prazo: { rotulo: "Prazo", tipos: ["data"] },
  prioridade: { rotulo: "Prioridade", tipos: ["escolha_unica"] },
} as const satisfies Record<string, { rotulo: string; tipos: readonly TipoPergunta[] }>;

export interface OpcaoDeDestino {
  valor: string;
  rotulo: string;
}

// a pergunta de várias pessoas só cabe no campo de pessoas que também aceita várias
export function destinosPossiveis(
  { tipo, varias }: Pick<Pergunta, "tipo" | "varias">,
  campos: readonly CampoEmVigor[],
): OpcaoDeDestino[] {
  const fixos = Object.entries(DESTINO_FIXO)
    .filter(([, d]) => (d.tipos as readonly TipoPergunta[]).includes(tipo))
    .map(([valor, d]) => ({ valor, rotulo: d.rotulo }));
  const personalizados = campos
    .filter((c) => CAMPO_COMPATIVEL[tipo].includes(c.tipo))
    .filter((c) => varias !== true || c.config.varias === true)
    .map((c) => ({ valor: `campo:${c.id}`, rotulo: `Campo: ${c.nome}` }));
  return [...fixos, ...personalizados];
}

export function sem(p: Pergunta, chave: "destino" | "opcoes" | "mostrarSe" | "varias"): Pergunta {
  const copia = { ...p };
  delete copia[chave];
  return copia;
}

// ao escolher o destino, a pergunta se ajusta ao que o servidor exige
export function comDestino(
  p: Pergunta,
  destino: string | undefined,
  campos: readonly CampoEmVigor[],
): Pergunta {
  const resto = sem(p, "destino");
  if (destino === undefined) return resto;
  if (destino === "nome") return { ...resto, destino, obrigatoria: true };
  if (destino === "prioridade") return { ...resto, destino, opcoes: [...OPCOES_DA_PRIORIDADE] };
  const campo = campos.find((c) => `campo:${c.id}` === destino);
  const opcoes = campo?.config.opcoes?.map((o) => o.nome);
  if (ehEscolha(p.tipo) && opcoes !== undefined && opcoes.length > 0) {
    return { ...resto, destino, opcoes };
  }
  return { ...resto, destino };
}

// trocar o tipo limpa o que deixou de valer (opções, destino incompatível)
export function comTipo(p: Pergunta, tipo: TipoPergunta): Pergunta {
  const base = { ...sem(sem(sem(p, "destino"), "opcoes"), "varias"), tipo };
  if (!ehEscolha(tipo)) return base;
  return { ...base, opcoes: p.opcoes ?? ["Opção 1", "Opção 2"] };
}

// o mostrarSe só aponta para uma pergunta de escolha que vem antes
export function escolhasAntes(perguntas: readonly Pergunta[], indice: number): Pergunta[] {
  return perguntas.slice(0, indice).filter((p) => ehEscolha(p.tipo));
}

// tira o mostrarSe que deixou de valer (a pergunta saiu, mudou de lugar ou perdeu a opção)
export function consertar(perguntas: readonly Pergunta[]): Pergunta[] {
  return perguntas.map((p, i) => {
    const m = p.mostrarSe;
    if (m === undefined) return p;
    const alvo = escolhasAntes(perguntas, i).find((x) => x.id === m.perguntaId);
    return alvo?.opcoes?.includes(m.igual) ? p : sem(p, "mostrarSe");
  });
}
