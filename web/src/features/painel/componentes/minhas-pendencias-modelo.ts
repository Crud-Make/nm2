import type { PainelJuridico } from "../api/juridico";
import type { ItemPendente, PessoaComPendencias } from "../api/pendencias-equipe";

// spec 097: tudo o que a pessoa logada tem para fazer vira um cartão do mesmo formato
export type TipoDoCartao = "tarefa" | "audiencia" | "documento" | "pendencia";
export type Filtro = "todas" | "prazos" | "audiencias" | "tarefas" | "documentos" | "pendencias";

export interface Cartao {
  chave: string;
  tipo: TipoDoCartao;
  titulo: string;
  cliente?: string;
  texto?: string;
  faltando: readonly string[];
  // tarefa: prazo; audiência: início
  quando?: string;
  fatal: boolean;
  destino: string;
}

export const FILTROS: readonly [Filtro, string][] = [
  ["todas", "Todas"],
  ["prazos", "Prazos"],
  ["audiencias", "Audiências"],
  ["tarefas", "Tarefas"],
  ["documentos", "Documentos"],
  ["pendencias", "Pendências"],
];

function doItem(item: ItemPendente): Cartao {
  const base = {
    chave: `${item.tipo}-${item.id}`,
    cliente: item.clienteNome,
    faltando: [] as readonly string[],
    quando: item.prazo,
    fatal: item.fatal,
    destino: item.destino,
  };
  if (item.tipo === "documento") {
    return {
      ...base,
      tipo: "documento",
      titulo: "Documentos da pasta",
      faltando: item.faltando ?? [],
    };
  }
  if (item.tipo === "pendencia") {
    const tipo = item.detalhe ?? "Pendência";
    const texto = item.titulo === tipo ? undefined : item.titulo;
    return { ...base, tipo: "pendencia", titulo: tipo, texto };
  }
  return { ...base, tipo: "tarefa", titulo: item.titulo };
}

type Audiencia = PainelJuridico["audienciasHoje"][number];

function daAudiencia(a: Audiencia): Cartao {
  return {
    chave: `audiencia-${a.id}`,
    tipo: "audiencia",
    titulo: a.titulo ?? "Audiência",
    faltando: [],
    quando: a.inicio,
    fatal: false,
    destino: `/audiencias/${a.id}`,
  };
}

// fatal primeiro, depois quem tem data (a mais próxima antes), o resto na ordem do servidor
function peso(c: Cartao): number {
  if (c.fatal) return 0;
  return c.quando === undefined ? 2 : 1;
}

export function ordenar(cartoes: readonly Cartao[]): Cartao[] {
  return cartoes
    .map((c, i) => ({ c, i }))
    .sort((a, b) => {
      const p = peso(a.c) - peso(b.c);
      if (p !== 0) return p;
      if (a.c.quando !== undefined && b.c.quando !== undefined) {
        return Date.parse(a.c.quando) - Date.parse(b.c.quando);
      }
      return a.i - b.i;
    })
    .map((x) => x.c);
}

export function montarCartoes(
  itens: readonly ItemPendente[],
  audiencias: readonly Audiencia[],
): Cartao[] {
  return ordenar([...audiencias.map(daAudiencia), ...itens.map(doItem)]);
}

const DO_FILTRO: Record<Exclude<Filtro, "todas" | "prazos">, TipoDoCartao> = {
  audiencias: "audiencia",
  tarefas: "tarefa",
  documentos: "documento",
  pendencias: "pendencia",
};

export function passa(c: Cartao, filtro: Filtro): boolean {
  if (filtro === "todas") return true;
  if (filtro === "prazos") return c.tipo === "tarefa" && (c.fatal || c.quando !== undefined);
  return c.tipo === DO_FILTRO[filtro];
}

export function contar(cartoes: readonly Cartao[]): Record<Filtro, number> {
  const conta = (f: Filtro) => cartoes.filter((c) => passa(c, f)).length;
  return {
    todas: cartoes.length,
    prazos: conta("prazos"),
    audiencias: conta("audiencias"),
    tarefas: conta("tarefas"),
    documentos: conta("documentos"),
    pendencias: conta("pendencias"),
  };
}

export interface Numeros {
  fatais: number;
  audiencias: number;
  documentos: number;
  pastas: number;
  tarefas: number;
  tarefasComPrazo: number;
}

export function numeros(
  minhas: PessoaComPendencias | undefined,
  cartoes: readonly Cartao[],
): Numeros {
  const docs = cartoes.filter((c) => c.tipo === "documento");
  const tarefas = cartoes.filter((c) => c.tipo === "tarefa");
  return {
    fatais: minhas?.fatais ?? tarefas.filter((c) => c.fatal).length,
    audiencias: cartoes.filter((c) => c.tipo === "audiencia").length,
    documentos: docs.reduce((s, c) => s + c.faltando.length, 0),
    pastas: docs.length,
    tarefas: tarefas.length,
    tarefasComPrazo: tarefas.filter((c) => c.quando !== undefined).length,
  };
}
