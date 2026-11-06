import type { ResultadoDaBusca } from "./api/busca";

type Tipo = ResultadoDaBusca["tipo"];

// rótulos e ordem dos grupos do NM ONE (useGlobalSearch.ts:36-55), só os tipos que o NM 2.0 já tem
export const ROTULO_DO_TIPO: Record<Tipo, string> = {
  processo: "Processos",
  contato: "Contatos",
  mensagem: "Conversas",
  tarefa: "Tarefas",
};

const ORDEM: Tipo[] = ["processo", "contato", "mensagem", "tarefa"];

export function agrupar(resultados: ResultadoDaBusca[]): [Tipo, ResultadoDaBusca[]][] {
  return ORDEM.map((t): [Tipo, ResultadoDaBusca[]] => [
    t,
    resultados.filter((r) => r.tipo === t),
  ]).filter(([, lista]) => lista.length > 0);
}

// mensagem do motivo do 503; a busca por texto continua (spec 056, item 9)
export function mensagemDoMotivo(motivo: string): string {
  if (motivo === "sem_chave") {
    return "A IA não está conectada. A busca por texto continua funcionando.";
  }
  if (motivo === "sem_credito") return "O limite de uso da IA deste mês acabou.";
  return "A IA não respondeu agora. Tente de novo em alguns segundos.";
}
