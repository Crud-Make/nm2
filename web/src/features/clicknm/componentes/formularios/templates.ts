import type { NovoFormulario, Pergunta } from "../../api/formularios";
import { CONFIG_PADRAO, OPCOES_DA_PRIORIDADE } from "./modelo";

// os templates do item 42 são dados do front (spec 055-F e F2); quem cria escolhe um ou começa do zero
export interface Template {
  chave: string;
  rotulo: string;
  formulario: NovoFormulario;
}

const contato: Pergunta[] = [
  { pagina: 0, id: "nome", tipo: "texto_curto", titulo: "Seu nome", obrigatoria: true },
  { pagina: 0, id: "email", tipo: "email", titulo: "E-mail", obrigatoria: false },
  { pagina: 0, id: "telefone", tipo: "telefone", titulo: "Telefone com DDD", obrigatoria: false },
];

const pedido: NovoFormulario = {
  nome: "Pedido",
  descricao: "Conte o que você precisa e retornamos pelo contato informado.",
  perguntas: [
    {
      pagina: 0,
      id: "assunto",
      tipo: "texto_curto",
      titulo: "Assunto",
      obrigatoria: true,
      destino: "nome",
    },
    ...contato,
    {
      pagina: 0,
      id: "detalhes",
      tipo: "texto_longo",
      titulo: "Detalhes do pedido",
      obrigatoria: true,
    },
    {
      pagina: 0,
      id: "ate",
      tipo: "data",
      titulo: "Precisa até quando?",
      obrigatoria: false,
      destino: "prazo",
    },
  ],
  config: { ...CONFIG_PADRAO, textoBotao: "Enviar pedido", mensagemFinal: "Recebemos seu pedido." },
};

const triagem: NovoFormulario = {
  nome: "Triagem de demanda",
  perguntas: [
    {
      pagina: 0,
      id: "resumo",
      tipo: "texto_curto",
      titulo: "Resumo da demanda",
      obrigatoria: true,
      destino: "nome",
    },
    ...contato,
    {
      pagina: 0,
      id: "area",
      tipo: "escolha_unica",
      titulo: "Área",
      obrigatoria: true,
      opcoes: ["Trabalhista", "Cível", "Família", "Previdenciário", "Outra"],
    },
    {
      pagina: 0,
      id: "qual_area",
      tipo: "texto_curto",
      titulo: "Qual área?",
      obrigatoria: true,
      mostrarSe: { perguntaId: "area", igual: "Outra" },
    },
    {
      pagina: 0,
      id: "relato",
      tipo: "texto_longo",
      titulo: "Relate o caso",
      obrigatoria: true,
      destino: "descricao",
    },
  ],
  config: { ...CONFIG_PADRAO, textoBotao: "Enviar demanda" },
};

const feedback: NovoFormulario = {
  nome: "Feedback",
  perguntas: [
    {
      pagina: 0,
      id: "nota",
      tipo: "escolha_unica",
      titulo: "Como foi o atendimento?",
      obrigatoria: true,
      opcoes: ["Ótimo", "Bom", "Regular", "Ruim"],
    },
    {
      pagina: 0,
      id: "comentario",
      tipo: "texto_longo",
      titulo: "Quer contar mais?",
      obrigatoria: false,
    },
    {
      pagina: 0,
      id: "nome",
      tipo: "texto_curto",
      titulo: "Seu nome (opcional)",
      obrigatoria: false,
    },
  ],
  config: { ...CONFIG_PADRAO, mensagemFinal: "Obrigado pela resposta." },
};

const solicitacao: NovoFormulario = {
  nome: "Solicitação interna",
  perguntas: [
    {
      pagina: 0,
      id: "titulo",
      tipo: "texto_curto",
      titulo: "O que precisa ser feito",
      obrigatoria: true,
      destino: "nome",
    },
    { pagina: 0, id: "quem", tipo: "texto_curto", titulo: "Quem está pedindo", obrigatoria: true },
    {
      pagina: 0,
      id: "urgencia",
      tipo: "escolha_unica",
      titulo: "Prioridade",
      obrigatoria: true,
      opcoes: [...OPCOES_DA_PRIORIDADE],
      destino: "prioridade",
    },
    { pagina: 0, id: "prazo", tipo: "data", titulo: "Prazo", obrigatoria: false, destino: "prazo" },
    {
      pagina: 0,
      id: "detalhes",
      tipo: "texto_longo",
      titulo: "Detalhes",
      obrigatoria: false,
      destino: "descricao",
    },
  ],
  config: { ...CONFIG_PADRAO, textoBotao: "Enviar solicitação", permitirReenviar: true },
};

// a candidatura em duas páginas: os dados e depois o currículo com a assinatura
const candidato: NovoFormulario = {
  nome: "Candidato",
  descricao: "Envie seus dados e o currículo para a vaga.",
  perguntas: [
    {
      pagina: 0,
      id: "nome",
      tipo: "texto_curto",
      titulo: "Nome completo",
      obrigatoria: true,
      destino: "nome",
    },
    { pagina: 0, id: "email", tipo: "email", titulo: "E-mail", obrigatoria: true },
    { pagina: 0, id: "telefone", tipo: "telefone", titulo: "Telefone com DDD", obrigatoria: true },
    {
      pagina: 0,
      id: "vaga",
      tipo: "escolha_unica",
      titulo: "Vaga",
      obrigatoria: true,
      opcoes: ["Advogado", "Estagiário", "Administrativo", "Outra"],
    },
    { pagina: 1, id: "curriculo", tipo: "arquivo", titulo: "Currículo", obrigatoria: true },
    {
      pagina: 1,
      id: "apresentacao",
      tipo: "texto_longo",
      titulo: "Conte um pouco sobre você",
      obrigatoria: false,
      destino: "descricao",
    },
    {
      pagina: 1,
      id: "assinatura",
      tipo: "assinatura",
      titulo: "Assinatura",
      ajuda: "Confirmo que as informações são verdadeiras.",
      obrigatoria: true,
    },
  ],
  config: {
    ...CONFIG_PADRAO,
    textoBotao: "Enviar candidatura",
    mensagemFinal: "Recebemos sua candidatura.",
  },
};

export const TEMPLATES: readonly Template[] = [
  { chave: "pedido", rotulo: "Pedido", formulario: pedido },
  { chave: "triagem", rotulo: "Triagem de demanda", formulario: triagem },
  { chave: "feedback", rotulo: "Feedback", formulario: feedback },
  { chave: "solicitacao", rotulo: "Solicitação interna", formulario: solicitacao },
  { chave: "candidato", rotulo: "Candidato", formulario: candidato },
];
