import type { EntradaDePrazo, IndiceFaltando } from "./api/calculos";

export type Forma = EntradaDePrazo["forma"];
export type Beneficio = EntradaDePrazo["beneficio"];

// rótulos e atalhos ficam na tela (spec 035, Front); a conta é do servidor
export const NOME_DA_FORMA: Record<Forma, string> = {
  djen_disponibilizacao: "DJEN — informar a data da disponibilização",
  djen_publicacao: "DJEN — informar a data da publicação",
  domicilio_consulta: "Domicílio Judicial Eletrônico — consulta realizada",
  domicilio_automatica: "Domicílio Judicial Eletrônico — ciência automática",
  correio: "Correio (aviso de recebimento)",
  oficial_justica: "Oficial de Justiça (juntada do mandado)",
  escrivao: "Ato do escrivão / secretaria",
  edital: "Edital (fim do prazo do edital)",
  carta_precatoria: "Carta precatória / rogatória (juntada)",
  termo_inicial_direto: "Informar diretamente o termo inicial",
};

export const NOME_DO_BENEFICIO: Record<Beneficio, string> = {
  nenhum: "Advogado / parte (prazo simples)",
  fazenda: "Fazenda Pública — prazo em dobro (CPC art. 183)",
  defensoria: "Defensoria Pública — prazo em dobro (CPC art. 186)",
  ministerio_publico: "Ministério Público — prazo em dobro (CPC art. 180)",
  litisconsortes: "Litisconsortes com procuradores diferentes (CPC art. 229)",
};

export const PRAZOS_FREQUENTES = [
  { dias: 5, rotulo: "Embargos de declaração", fundamento: "CPC art. 1.023" },
  { dias: 15, rotulo: "Contestação", fundamento: "CPC art. 335" },
  { dias: 15, rotulo: "Apelação / recursos em geral", fundamento: "CPC art. 1.003, §5º" },
  { dias: 15, rotulo: "Cumprimento voluntário da sentença", fundamento: "CPC art. 523" },
  { dias: 15, rotulo: "Impugnação ao cumprimento de sentença", fundamento: "CPC art. 525" },
  { dias: 30, rotulo: "Ação rescisória — resposta", fundamento: "CPC art. 970" },
  { dias: 10, rotulo: "Manifestação sobre documentos", fundamento: "CPC art. 437, §1º" },
  { dias: 3, rotulo: "Agravo interno / prazo curto", fundamento: "CPC art. 218, §3º" },
];

export const NOME_DO_INDICE: Record<IndiceFaltando["indice"], string> = {
  inpc: "INPC",
  selic: "SELIC",
  poupanca: "poupança",
  salario_minimo: "salário mínimo",
};

export function mascaraDeData(v: string): string {
  const n = v.replace(/\D/g, "").slice(0, 8);
  if (n.length <= 2) return n;
  if (n.length <= 4) return `${n.slice(0, 2)}/${n.slice(2)}`;
  return `${n.slice(0, 2)}/${n.slice(2, 4)}/${n.slice(4)}`;
}

// dd/mm/aaaa -> AAAA-MM-DD; null se a data não existe
export function paraIso(texto: string): string | null {
  const m = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(texto);
  if (m === null) return null;
  const [, d = "", mes = "", a = ""] = m;
  const data = new Date(Number(a), Number(mes) - 1, Number(d));
  if (data.getDate() !== Number(d) || data.getMonth() !== Number(mes) - 1) return null;
  return `${a}-${mes}-${d}`;
}

export function dataBr(iso: string): string {
  const [a, m, d] = iso.split("-");
  return `${d}/${m}/${a}`;
}

export function diaDaSemana(iso: string): string {
  const [a, m, d] = iso.split("-").map(Number);
  return new Date(a ?? 0, (m ?? 1) - 1, d ?? 1).toLocaleDateString("pt-BR", { weekday: "long" });
}

const MESES = ["jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"];

// AAAA-MM -> mar/2026
export function mesBr(mes: string): string {
  const [a, m] = mes.split("-");
  return `${MESES[Number(m) - 1] ?? m}/${a}`;
}

export function hojeBr(): string {
  return new Date().toLocaleDateString("pt-BR", { timeZone: "America/Sao_Paulo" });
}

const real = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });

export function dinheiro(centavos: number): string {
  return real.format(centavos / 100);
}

// "1.234,56" -> 123456; null se não for valor
export function paraCentavos(texto: string): number | null {
  const limpo = texto
    .replace(/\./g, "")
    .replace(",", ".")
    .replace(/[^\d.]/g, "");
  if (limpo === "") return null;
  const n = Number(limpo);
  return Number.isFinite(n) ? Math.round(n * 100) : null;
}

export function textoDoFaltando(f: IndiceFaltando): string {
  return `Faltam os índices de ${NOME_DO_INDICE[f.indice]} de ${f.meses.map(mesBr).join(", ")}`;
}
