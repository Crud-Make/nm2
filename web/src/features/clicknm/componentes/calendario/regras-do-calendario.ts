import type { EdicaoDaTarefa } from "../../api/ficha";
import type { TarefaNaLista } from "../../api/tipos";
import { doCampo, paraCampo } from "../../datas";

export type Escala = "mes" | "semana" | "dia";

const UM_DIA = 86_400_000;

// dias como "aaaa-mm-dd", contados em UTC para a conta não depender do fuso da máquina
function emMs(dia: string) {
  return Date.parse(`${dia}T00:00:00Z`);
}

function deMs(ms: number) {
  return new Date(ms).toISOString().slice(0, 10);
}

export function somarDias(dia: string, n: number) {
  return deMs(emMs(dia) + n * UM_DIA);
}

export function diasEntre(de: string, ate: string) {
  return Math.round((emMs(ate) - emMs(de)) / UM_DIA);
}

export function hoje() {
  return paraCampo(new Date().toISOString(), false);
}

function diaDaSemana(dia: string) {
  return new Date(emMs(dia)).getUTCDay();
}

// a semana começa no domingo, como no calendário de parede
function inicioDaSemana(dia: string) {
  return somarDias(dia, -diaDaSemana(dia));
}

function primeiroDoMes(dia: string) {
  return `${dia.slice(0, 8)}01`;
}

function ultimoDoMes(dia: string) {
  const d = new Date(emMs(primeiroDoMes(dia)));
  d.setUTCMonth(d.getUTCMonth() + 1);
  return somarDias(deMs(d.getTime()), -1);
}

// as semanas visíveis (dia = uma semana de um dia só)
export function semanasVisiveis(escala: Escala, ancora: string): string[][] {
  if (escala === "dia") return [[ancora]];
  const de = escala === "mes" ? inicioDaSemana(primeiroDoMes(ancora)) : inicioDaSemana(ancora);
  const fim = escala === "mes" ? ultimoDoMes(ancora) : ancora;
  const semanas: string[][] = [];
  for (let s = de; s <= fim; s = somarDias(s, 7)) {
    semanas.push(Array.from({ length: 7 }, (_, i) => somarDias(s, i)));
  }
  return semanas;
}

export function periodoVisivel(semanas: readonly string[][]) {
  const dias = semanas.flat();
  return { de: dias[0] ?? "", ate: dias[dias.length - 1] ?? "" };
}

export function andar(escala: Escala, ancora: string, sentido: 1 | -1) {
  if (escala === "dia") return somarDias(ancora, sentido);
  if (escala === "semana") return somarDias(ancora, 7 * sentido);
  const d = new Date(emMs(primeiroDoMes(ancora)));
  d.setUTCMonth(d.getUTCMonth() + sentido);
  return deMs(d.getTime());
}

const MES = new Intl.DateTimeFormat("pt-BR", {
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});
const DIA = new Intl.DateTimeFormat("pt-BR", {
  dateStyle: "short",
  timeZone: "UTC",
});
const DIA_LONGO = new Intl.DateTimeFormat("pt-BR", {
  dateStyle: "full",
  timeZone: "UTC",
});

export function formatarDia(dia: string) {
  return DIA.format(new Date(emMs(dia)));
}

export function rotuloDoPeriodo(escala: Escala, ancora: string, semanas: readonly string[][]) {
  if (escala === "mes") return MES.format(new Date(emMs(ancora)));
  if (escala === "dia") return DIA_LONGO.format(new Date(emMs(ancora)));
  const { de, ate } = periodoVisivel(semanas);
  return `${formatarDia(de)} a ${formatarDia(ate)}`;
}

// início–prazo em dias; quem só tem uma das datas fica num dia só
export function intervaloDe(t: TarefaNaLista) {
  const fim = t.prazo ?? t.inicio;
  if (fim === undefined) return undefined;
  const diaFim = paraCampo(fim, false);
  const diaIni = t.inicio === undefined ? diaFim : paraCampo(t.inicio, false);
  return diaIni <= diaFim ? { de: diaIni, ate: diaFim } : { de: diaFim, ate: diaFim };
}

function moverIso(iso: string, dias: number) {
  return new Date(Date.parse(iso) + dias * UM_DIA).toISOString();
}

// soltar num dia: o prazo vai para ele e o início anda junto (mantém a duração);
// a tarefa sem data ganha o prazo no dia
export function datasAoSoltar(t: TarefaNaLista, dia: string): EdicaoDaTarefa | undefined {
  const base = t.prazo ?? t.inicio;
  if (base === undefined) return { prazo: doCampo(dia, false) };
  const delta = diasEntre(paraCampo(base, false), dia);
  if (delta === 0) return undefined;
  const corpo: EdicaoDaTarefa = {};
  if (t.prazo !== undefined) corpo.prazo = moverIso(t.prazo, delta);
  if (t.inicio !== undefined) corpo.inicio = moverIso(t.inicio, delta);
  return corpo;
}

export interface Faixa {
  tarefa: TarefaNaLista;
  coluna: number;
  largura: number;
  linha: number;
  continuaAntes: boolean;
  continuaDepois: boolean;
}

// as faixas de uma semana, cada uma na primeira linha livre
export function faixasDaSemana(tarefas: readonly TarefaNaLista[], dias: readonly string[]) {
  const de = dias[0] ?? "";
  const ate = dias[dias.length - 1] ?? "";
  const tocam = tarefas
    .map((tarefa) => ({ tarefa, intervalo: intervaloDe(tarefa) }))
    .filter(({ intervalo: i }) => i !== undefined && i.de <= ate && i.ate >= de)
    .map(({ tarefa, intervalo: i }) => {
      const ini = i === undefined || i.de < de ? de : i.de;
      const fim = i === undefined || i.ate > ate ? ate : i.ate;
      const coluna = diasEntre(de, ini);
      const antes = i !== undefined && i.de < de;
      return {
        tarefa,
        coluna,
        largura: diasEntre(ini, fim) + 1,
        antes,
        depois: (i?.ate ?? "") > ate,
      };
    })
    .sort((a, b) => a.coluna - b.coluna || b.largura - a.largura);
  const fimDaLinha: number[] = [];
  return tocam.map((f): Faixa => {
    let linha = fimDaLinha.findIndex((fim) => fim < f.coluna);
    if (linha === -1) linha = fimDaLinha.length;
    fimDaLinha[linha] = f.coluna + f.largura - 1;
    return {
      tarefa: f.tarefa,
      coluna: f.coluna,
      largura: f.largura,
      linha,
      continuaAntes: f.antes,
      continuaDepois: f.depois,
    };
  });
}
