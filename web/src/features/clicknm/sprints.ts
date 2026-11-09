import type { Lista, Pasta } from "./api/tipos";
import { formatarDuracao } from "./tempo";

// regras da tela de sprints (055-J); as datas chegam AAAA-MM-DD e não passam pelo fuso do navegador

export const DIAS_DA_SEMANA = [
  "Domingo",
  "Segunda",
  "Terça",
  "Quarta",
  "Quinta",
  "Sexta",
  "Sábado",
] as const;

export function ddmm(dia: string): string {
  const [, mes = "", d = ""] = dia.split("-");
  return `${d}/${mes}`;
}

export function ddmmaaaa(dia: string): string {
  const [ano = ""] = dia.split("-");
  return `${ddmm(dia)}/${ano}`;
}

// a prévia do nome, como o servidor monta: {N}, {INICIO} e {FIM} com as datas em dd/mm
export function nomeDoModelo(modelo: string, n: number, inicio: string, fim: string): string {
  return modelo
    .replaceAll("{N}", String(n))
    .replaceAll("{INICIO}", ddmm(inicio))
    .replaceAll("{FIM}", ddmm(fim));
}

function diaUTC(dia: string): number {
  return Date.parse(`${dia}T00:00:00Z`) / 86_400_000;
}

// hoje em São Paulo, AAAA-MM-DD
export function hojeEmSaoPaulo(agora: Date = new Date()): string {
  return agora.toLocaleDateString("sv-SE", { timeZone: "America/Sao_Paulo" });
}

// contando o dia de hoje; 0 depois do fim
export function diasQueFaltam(fim: string, hoje: string): number {
  return Math.max(0, diaUTC(fim) - diaUTC(hoje) + 1);
}

export function textoDosDias(fim: string, hoje: string): string {
  const n = diasQueFaltam(fim, hoje);
  if (n === 0) return "terminou";
  return n === 1 ? "último dia" : `faltam ${n} dias`;
}

// estimativa vem em minutos; pontos, como estão
export function formatarMedida(valor: number, medida: "estimativa" | "pontos"): string {
  if (medida === "estimativa") return formatarDuracao(Math.round(valor) * 60);
  const n = Number.isInteger(valor) ? valor : Number(valor.toFixed(1));
  return `${n.toLocaleString("pt-BR")} ${n === 1 ? "ponto" : "pontos"}`;
}

export function ehPastaDeSprints(pasta: Pasta): boolean {
  return pasta.listas.some((l) => l.sprint !== undefined);
}

// o id da lista que o aviso sprint_fechou leva em destino.rota (/clicknm/listas/<id>)
export function listaDaRota(rota: string | undefined): string | undefined {
  const achado = rota?.match(/^\/clicknm\/listas\/([0-9a-f-]{36})(?:[/?#]|$)/i);
  return achado?.[1];
}

export function rotuloDaSprint(lista: Lista): string | undefined {
  const s = lista.sprint;
  return s && `${ddmm(s.inicio)} – ${ddmm(s.fim)}`;
}
