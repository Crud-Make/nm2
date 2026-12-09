import type { FiltroDeResultado } from "./api/atendimentos";

// a aba e o que está aberto vêm da URL: o link "ver atendimentos desta conversa" da caixa cai direto na lista
export interface BuscaDoAgente {
  // sem aba = Configuração
  aba?: "atendimentos" | "identidade" | "ensinar";
  // id do agente criado aberto: a Configuração e os Atendimentos são dele (spec 029)
  agente?: string;
  resultado?: FiltroDeResultado;
  conversa?: string;
  atendimento?: string;
}

const FILTROS: readonly string[] = ["respondeu", "passou", "filtrado", "falhou"];
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

const ehFiltro = (valor: unknown): valor is FiltroDeResultado =>
  typeof valor === "string" && FILTROS.includes(valor);
const uuid = (valor: unknown) =>
  typeof valor === "string" && UUID.test(valor) ? valor : undefined;

// valor fora do contrato some da URL em vez de virar 400 na API
export function validarBuscaDoAgente(busca: Record<string, unknown>): BuscaDoAgente {
  const agente = uuid(busca.agente);
  const doAgente = agente === undefined ? {} : { agente };
  if (busca.aba === "identidade") return { aba: "identidade" };
  if (busca.aba === "ensinar") return { aba: "ensinar" };
  if (busca.aba !== "atendimentos") return doAgente;
  return {
    ...doAgente,
    aba: "atendimentos",
    resultado: ehFiltro(busca.resultado) ? busca.resultado : undefined,
    conversa: uuid(busca.conversa),
    atendimento: uuid(busca.atendimento),
  };
}
