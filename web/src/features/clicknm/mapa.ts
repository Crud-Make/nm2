import type { EntradaStatus, Grupo, Status } from "./api/tipos";
import type { ItemDoMapa } from "./api/status";
import { GRUPOS } from "./regras";

// status em edição; chave local porque o novo ainda não tem id
export interface Rascunho {
  chave: string;
  id?: string;
  nome: string;
  cor: string;
  grupo: Grupo;
  limiteAndamento?: number;
}

export function rascunhoDe(status: readonly Status[]): Rascunho[] {
  return status.map((s) => ({
    chave: s.id,
    id: s.id,
    nome: s.nome,
    cor: s.cor,
    grupo: s.grupo,
    limiteAndamento: s.limiteAndamento,
  }));
}

// status que existiam e não estão mais no rascunho: as tarefas deles precisam de destino
export function statusQueSaem(atuais: readonly Status[], rascunho: readonly Rascunho[]) {
  const ficam = new Set(rascunho.flatMap((r) => (r.id === undefined ? [] : [r.id])));
  return atuais.filter((s) => !ficam.has(s.id));
}

// destino sugerido: o de mesmo nome, senão o primeiro do mesmo grupo (a tarefa não muda de situação)
export function destinoSugerido(saindo: Status, destinos: readonly Rascunho[]) {
  const nome = saindo.nome.toLowerCase();
  const igual = destinos.find((d) => d.nome.trim().toLowerCase() === nome);
  return (igual ?? destinos.find((d) => d.grupo === saindo.grupo) ?? destinos[0])?.chave;
}

export function mapaInicial(saem: readonly Status[], destinos: readonly Rascunho[]) {
  const escolhas: Record<string, string> = {};
  for (const s of saem) {
    const chave = destinoSugerido(s, destinos);
    if (chave !== undefined) escolhas[s.id] = chave;
  }
  return escolhas;
}

export function montarMapa(
  saem: readonly Status[],
  escolhas: Readonly<Record<string, string>>,
  destinos: readonly Rascunho[],
): ItemDoMapa[] {
  return saem.flatMap((s): ItemDoMapa[] => {
    const destino = destinos.find((d) => d.chave === escolhas[s.id]);
    if (destino === undefined) return [];
    return destino.id === undefined
      ? [{ deStatusId: s.id, paraNome: destino.nome.trim() }]
      : [{ deStatusId: s.id, paraStatusId: destino.id }];
  });
}

// a ordem gravada é a posição: grupos na ordem fixa, e dentro do grupo a ordem do rascunho
export function entradasDe(rascunho: readonly Rascunho[]): EntradaStatus[] {
  return GRUPOS.flatMap((grupo) =>
    rascunho
      .filter((r) => r.grupo === grupo)
      .map((r) => ({
        ...(r.id === undefined ? {} : { id: r.id }),
        nome: r.nome.trim(),
        cor: r.cor,
        grupo,
        ...(r.limiteAndamento === undefined ? {} : { limiteAndamento: r.limiteAndamento }),
      })),
  );
}

export function problemaDoRascunho(rascunho: readonly Rascunho[]): string | undefined {
  if (!rascunho.some((r) => r.grupo === "nao_iniciado"))
    return "Não iniciado precisa de ao menos um status";
  if (!rascunho.some((r) => r.grupo === "fechado")) return "Fechado precisa de ao menos um status";
  const nomes = rascunho.map((r) => r.nome.trim().toLowerCase());
  if (nomes.some((n) => n === "" || n.length > 40))
    return "Todo status precisa de nome (até 40 letras)";
  const repetido = nomes.find((n, i) => nomes.indexOf(n) !== i);
  if (repetido !== undefined) return `Há dois status com o nome "${repetido}"`;
  if (rascunho.some((r) => !limiteValido(r.limiteAndamento)))
    return "O limite de andamento vai de 1 a 999 (vazio = sem limite)";
  return undefined;
}

function limiteValido(limite: number | undefined) {
  return limite === undefined || (Number.isInteger(limite) && limite >= 1 && limite <= 999);
}
