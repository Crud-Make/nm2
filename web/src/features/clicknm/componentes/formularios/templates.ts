import type { NovoFormulario, Pergunta } from "../../api/formularios";
import { CONFIG_PADRAO, OPCOES_DA_PRIORIDADE } from "./modelo";

// os modelos do F1 são dados do front (spec 055-F); quem cria escolhe um ou começa do zero
export interface Template {
  chave: string;
  rotulo: string;
  formulario: NovoFormulario;
}

const contato: Pergunta[] = [
  { id: "nome", tipo: "texto_curto", titulo: "Seu nome", obrigatoria: true },
  { id: "email", tipo: "email", titulo: "E-mail", obrigatoria: false },
  { id: "telefone", tipo: "telefone", titulo: "Telefone com DDD", obrigatoria: false },
];

const pedido: NovoFormulario = {
  nome: "Pedido",
  descricao: "Conte o que você precisa e retornamos pelo contato informado.",
  perguntas: [
    { id: "assunto", tipo: "texto_curto", titulo: "Assunto", obrigatoria: true, destino: "nome" },
    ...contato,
    { id: "detalhes", tipo: "texto_longo", titulo: "Detalhes do pedido", obrigatoria: true },
    {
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
      id: "resumo",
      tipo: "texto_curto",
      titulo: "Resumo da demanda",
      obrigatoria: true,
      destino: "nome",
    },
    ...contato,
    {
      id: "area",
      tipo: "escolha_unica",
      titulo: "Área",
      obrigatoria: true,
      opcoes: ["Trabalhista", "Cível", "Família", "Previdenciário", "Outra"],
    },
    {
      id: "qual_area",
      tipo: "texto_curto",
      titulo: "Qual área?",
      obrigatoria: true,
      mostrarSe: { perguntaId: "area", igual: "Outra" },
    },
    {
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
      id: "nota",
      tipo: "escolha_unica",
      titulo: "Como foi o atendimento?",
      obrigatoria: true,
      opcoes: ["Ótimo", "Bom", "Regular", "Ruim"],
    },
    { id: "comentario", tipo: "texto_longo", titulo: "Quer contar mais?", obrigatoria: false },
    { id: "nome", tipo: "texto_curto", titulo: "Seu nome (opcional)", obrigatoria: false },
  ],
  config: { ...CONFIG_PADRAO, mensagemFinal: "Obrigado pela resposta." },
};

const solicitacao: NovoFormulario = {
  nome: "Solicitação interna",
  perguntas: [
    {
      id: "titulo",
      tipo: "texto_curto",
      titulo: "O que precisa ser feito",
      obrigatoria: true,
      destino: "nome",
    },
    { id: "quem", tipo: "texto_curto", titulo: "Quem está pedindo", obrigatoria: true },
    {
      id: "urgencia",
      tipo: "escolha_unica",
      titulo: "Prioridade",
      obrigatoria: true,
      opcoes: [...OPCOES_DA_PRIORIDADE],
      destino: "prioridade",
    },
    { id: "prazo", tipo: "data", titulo: "Prazo", obrigatoria: false, destino: "prazo" },
    {
      id: "detalhes",
      tipo: "texto_longo",
      titulo: "Detalhes",
      obrigatoria: false,
      destino: "descricao",
    },
  ],
  config: { ...CONFIG_PADRAO, textoBotao: "Enviar solicitação", permitirReenviar: true },
};

export const TEMPLATES: readonly Template[] = [
  { chave: "pedido", rotulo: "Pedido", formulario: pedido },
  { chave: "triagem", rotulo: "Triagem de demanda", formulario: triagem },
  { chave: "feedback", rotulo: "Feedback", formulario: feedback },
  { chave: "solicitacao", rotulo: "Solicitação interna", formulario: solicitacao },
];
