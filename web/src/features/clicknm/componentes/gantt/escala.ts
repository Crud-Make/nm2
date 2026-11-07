import type { TarefaNaLista } from "../../api/tipos";
import type { ConfigVisualizacao } from "../../api/visualizacoes";
import { paraCampo } from "../../datas";

export type Escala = NonNullable<ConfigVisualizacao["escala"]>;

const UM_DIA = 86_400_000;

// largura de um dia e quantos dias a janela mostra, por escala
export const MEDIDAS: Record<Escala, { pxPorDia: number; dias: number }> = {
  dia: { pxPorDia: 36, dias: 28 },
  semana: { pxPorDia: 18, dias: 84 },
  mes: { pxPorDia: 5, dias: 182 },
};

// dia do calendário (YYYY-MM-DD) como número de dias desde 1970, sem fuso
export function diaDe(texto: string): number {
  const [a = 0, m = 1, d = 1] = texto.split("-").map(Number);
  return Date.UTC(a, m - 1, d) / UM_DIA;
}

export function textoDoDia(dia: number): string {
  return new Date(dia * UM_DIA).toISOString().slice(0, 10);
}

// o dia da data no fuso do escritório
export function diaDaData(iso: string): number {
  return diaDe(paraCampo(iso, false));
}

export const hoje = () => diaDaData(new Date().toISOString());

// 0 = domingo, 6 = sábado
export const diaDaSemana = (dia: number) => new Date(dia * UM_DIA).getUTCDay();

// começo da janela: na semana, a segunda de duas semanas atrás; no mês, o dia 1 do mês passado
export function inicioDaJanela(escala: Escala, base: number): number {
  if (escala === "dia") return base - 3;
  if (escala === "semana") return base - ((diaDaSemana(base) + 6) % 7) - 14;
  const d = new Date(base * UM_DIA);
  return Date.UTC(d.getUTCFullYear(), d.getUTCMonth() - 1, 1) / UM_DIA;
}

export interface Trecho {
  de: number;
  ate: number;
  marco: boolean;
}

// com as duas datas, a barra; com uma só, o marco nela
export function trechoDa(t: TarefaNaLista): Trecho | undefined {
  const de = t.inicio === undefined ? undefined : diaDaData(t.inicio);
  const ate = t.prazo === undefined ? undefined : diaDaData(t.prazo);
  if (de !== undefined && ate !== undefined) return { de, ate: Math.max(de, ate), marco: false };
  const unica = de ?? ate;
  return unica === undefined ? undefined : { de: unica, ate: unica, marco: true };
}

// a data andando n dias, com a mesma hora (o fuso do escritório não tem horário de verão)
export function andar(iso: string, dias: number): string {
  return new Date(new Date(iso).getTime() + dias * UM_DIA).toISOString();
}

// o que o PATCH leva: a barra inteira anda as duas datas; a ponta, só o prazo (sem passar do início)
export function datasMovidas(t: TarefaNaLista, dias: number, soPrazo: boolean) {
  if (soPrazo) {
    if (t.prazo === undefined) return undefined;
    const prazo = andar(t.prazo, dias);
    if (t.inicio !== undefined && new Date(prazo) < new Date(t.inicio)) return undefined;
    return { prazo };
  }
  return {
    ...(t.inicio !== undefined && { inicio: andar(t.inicio, dias) }),
    ...(t.prazo !== undefined && { prazo: andar(t.prazo, dias) }),
  };
}

const MES = new Intl.DateTimeFormat("pt-BR", { month: "short", year: "2-digit", timeZone: "UTC" });

// rótulos do cabeçalho: todo dia no dia, a segunda na semana, o dia 1 no mês
export function marcasDoCabecalho(escala: Escala, inicio: number, dias: number) {
  const marcas: { dia: number; texto: string }[] = [];
  for (let dia = inicio; dia < inicio + dias; dia++) {
    const [, m = "", d = ""] = textoDoDia(dia).split("-");
    if (escala === "dia") marcas.push({ dia, texto: d });
    else if (escala === "semana" && diaDaSemana(dia) === 1)
      marcas.push({ dia, texto: `${d}/${m}` });
    else if (escala === "mes" && d === "01") {
      marcas.push({ dia, texto: MES.format(new Date(dia * UM_DIA)) });
    }
  }
  return marcas;
}
