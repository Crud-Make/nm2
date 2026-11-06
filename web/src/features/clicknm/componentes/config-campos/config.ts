import type { CampoEmVigor, ConfigCampo, DonoCampo, TipoCampo } from "../../api/campos";
import type { Espaco } from "../../api/tipos";

export const ROTULO_DO_TIPO_CAMPO: Record<TipoCampo, string> = {
  texto: "Texto",
  texto_longo: "Texto longo",
  numero: "Número",
  moeda: "Moeda",
  data: "Data",
  lista_suspensa: "Lista suspensa",
  etiquetas: "Etiquetas",
  caixa: "Caixa de seleção",
  email: "E-mail",
  telefone: "Telefone",
  url: "URL",
  pessoas: "Pessoas",
  arquivos: "Arquivos",
  avaliacao: "Avaliação",
  progresso: "Progresso",
  local: "Local",
  formula: "Fórmula",
  relacao: "Relação",
  votacao: "Votação",
};

export const TIPOS_CAMPO = Object.keys(ROTULO_DO_TIPO_CAMPO) as TipoCampo[];

export const ROTULO_DA_ORIGEM: Record<CampoEmVigor["origem"], string> = {
  espaco: "do espaço",
  pasta: "da pasta",
  lista: "desta lista",
  adicionado: "acrescentado",
};

// a fórmula só cita campos que dão número
export const TIPOS_NA_FORMULA: readonly TipoCampo[] = ["numero", "moeda", "avaliacao", "progresso"];

// só as propriedades do tipo vão ao servidor (outra propriedade = 422); o que falta ganha o padrão
export function configDoTipo(tipo: TipoCampo, c: ConfigCampo): ConfigCampo | undefined {
  switch (tipo) {
    case "numero":
      return { casas: c.casas ?? 0 };
    case "moeda":
      return { moeda: c.moeda ?? "BRL" };
    case "lista_suspensa":
    case "etiquetas":
      return { opcoes: c.opcoes ?? [] };
    case "pessoas":
      return { varias: c.varias ?? false };
    case "avaliacao":
      return { maximo: c.maximo ?? 5 };
    case "progresso":
      return { modo: c.modo ?? "manual" };
    case "formula":
      return { expressao: c.expressao ?? "" };
    case "relacao":
      return c.listaId === undefined ? {} : { listaId: c.listaId };
    default:
      return undefined;
  }
}

export interface NoDaArvore {
  dono: DonoCampo;
  rotulo: string;
}

// os níveis onde um campo nasce, na ordem da árvore
export function niveisDaArvore(espacos: readonly Espaco[]): NoDaArvore[] {
  const nos: NoDaArvore[] = [
    { dono: { tipo: "escritorio" }, rotulo: "Escritório (só onde for acrescentado)" },
  ];
  for (const e of espacos) {
    nos.push({ dono: { tipo: "espaco", id: e.id }, rotulo: `Espaço ${e.nome}` });
    for (const p of e.pastas) {
      nos.push({ dono: { tipo: "pasta", id: p.id }, rotulo: `Pasta ${p.nome}` });
      for (const l of p.listas)
        nos.push({ dono: { tipo: "lista", id: l.id }, rotulo: `Lista ${l.nome}` });
    }
    for (const l of e.listas)
      nos.push({ dono: { tipo: "lista", id: l.id }, rotulo: `Lista ${l.nome}` });
  }
  return nos;
}

export function chaveDoDono(dono: DonoCampo): string {
  return dono.id === undefined ? dono.tipo : `${dono.tipo}:${dono.id}`;
}

// nó que não está na árvore (privado sem acesso) aparece só pelo nível
const NIVEL: Record<DonoCampo["tipo"], string> = {
  escritorio: "Escritório",
  espaco: "Espaço",
  pasta: "Pasta",
  lista: "Lista",
};

export function rotuloDoDono(dono: DonoCampo, nos: readonly NoDaArvore[]): string {
  const chave = chaveDoDono(dono);
  return nos.find((n) => chaveDoDono(n.dono) === chave)?.rotulo ?? NIVEL[dono.tipo];
}

export function plural(n: number, um: string, varios: string): string {
  return `${n.toLocaleString("pt-BR")} ${n === 1 ? um : varios}`;
}

// a primeira linha de um seletor que depende da lista de campos
export function rotuloDoSeletor(
  consulta: { isPending: boolean; isError: boolean },
  quantos: number,
  vazio: string,
  pronto: string,
): string {
  if (consulta.isPending) return "Carregando os campos";
  if (consulta.isError) return "Não foi possível carregar os campos";
  return quantos === 0 ? vazio : pronto;
}
