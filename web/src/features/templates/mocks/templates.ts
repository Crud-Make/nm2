import type { Template } from "@/api/tipos";

// só o modo mock usa estes exemplos
export const templatesDeExemplo: Template[] = [
  {
    id: "0199a1f0-0000-7000-8000-0000000000a1",
    nome: "retorno_do_processo",
    idioma: "pt_BR",
    categoria: "utilidade",
    situacao: "aprovado",
    texto: "Olá {{1}}, temos novidade no seu processo. Podemos falar?",
    variaveis: [{ nome: "1", exemplo: "Maria" }],
  },
  {
    id: "0199a1f0-0000-7000-8000-0000000000a2",
    nome: "lembrete_de_audiencia",
    idioma: "pt_BR",
    categoria: "utilidade",
    situacao: "aprovado",
    texto: "{{1}}, sua audiência é em {{2}}. Responda para confirmar.",
    variaveis: [
      { nome: "1", exemplo: "Maria" },
      { nome: "2", exemplo: "12/11/2026 às 14:00" },
    ],
  },
  {
    id: "0199a1f0-0000-7000-8000-0000000000a3",
    nome: "promocao_de_consulta",
    idioma: "pt_BR",
    categoria: "marketing",
    situacao: "recusado",
    motivoRecusa: "Texto promocional em categoria de utilidade",
    texto: "Consulta com desconto, {{1}}!",
    variaveis: [{ nome: "1", exemplo: "Maria" }],
  },
  {
    id: "0199a1f0-0000-7000-8000-0000000000a4",
    nome: "retorno_do_processo",
    idioma: "pt",
    categoria: "utilidade",
    situacao: "em_analise",
    texto: "Olá {{1}}, temos novidade no seu processo.",
    variaveis: [{ nome: "1", exemplo: "Maria" }],
  },
];
