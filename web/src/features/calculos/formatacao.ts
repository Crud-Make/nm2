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

// ---- planilha de cálculo (spec 094): o servidor manda e recebe texto exato, a tela mostra em português

const decimal = new Intl.NumberFormat("pt-BR", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});
const inteiro = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 0 });

// "1234.56" -> "1.234,56" (sem o R$, para o campo)
export function moedaDaApi(valor: string): string {
  const n = Number(valor);
  return Number.isFinite(n) && valor.trim() !== "" ? decimal.format(n) : "";
}

// digitação de dinheiro: os dígitos são centavos, "123456" -> "1.234,56"
export function mascaraDeMoeda(texto: string): string {
  const digitos = texto
    .replace(/\D/g, "")
    .replace(/^0+(?=\d)/, "")
    .slice(0, 15);
  if (digitos === "") return "";
  return decimal.format(Number(digitos) / 100);
}

// "1.234,56" -> "1234.56"; "2,5" -> "2.5" (moeda, decimal e percentual vão assim para o servidor)
export function numeroParaApi(texto: string): string {
  return texto.replace(/\./g, "").replace(",", ".").trim();
}

// "2.5" -> "2,5"
export function numeroDaApi(valor: string): string {
  return valor.replace(".", ",");
}

// mm/aaaa enquanto digita; aceita colar AAAA-MM e "3/" vira "03/"
export function mascaraDeMes(v: string): string {
  const iso = /^\s*(\d{4})-(\d{1,2})\s*$/.exec(v);
  if (iso !== null) return `${(iso[2] ?? "").padStart(2, "0")}/${iso[1] ?? ""}`;
  const comZero = /^\d\//.test(v) ? `0${v}` : v;
  const n = comZero.replace(/\D/g, "").slice(0, 6);
  if (n.length === 2 && comZero.includes("/")) return `${n}/`;
  return n.length <= 2 ? n : `${n.slice(0, 2)}/${n.slice(2)}`;
}

// mm/aaaa -> o mês seguinte em mm/aaaa; null se o texto não é um mês
export function mesSeguinte(texto: string): string | null {
  const iso = mesParaIso(texto);
  if (iso === null) return null;
  const [a = 0, m = 1] = iso.split("-").map(Number);
  return m === 12 ? `01/${a + 1}` : `${String(m + 1).padStart(2, "0")}/${a}`;
}

// mm/aaaa -> AAAA-MM; null se o mês não existe
export function mesParaIso(texto: string): string | null {
  const m = /^(\d{2})\/(\d{4})$/.exec(texto);
  if (m === null) return null;
  const [, mes = "", ano = ""] = m;
  return Number(mes) >= 1 && Number(mes) <= 12 ? `${ano}-${mes}` : null;
}

// AAAA-MM -> mm/aaaa
export function mesNumerico(iso: string): string {
  const [a, m] = iso.split("-");
  return `${m}/${a}`;
}

function mesAnterior(iso: string): string {
  const [a = 0, m = 1] = iso.split("-").map(Number);
  return m === 1 ? `${a - 1}-12` : `${a}-${String(m - 1).padStart(2, "0")}`;
}

// valor do resultado no formato da tela, pelo tipo que o motor declarou
export function valorDoCalculo(valor: string | null | undefined, tipo: string): string {
  if (valor === null || valor === undefined || valor === "") return "—";
  const n = Number(valor);
  if (tipo === "moeda") return Number.isFinite(n) ? real.format(n) : valor;
  if (tipo === "percentual") return Number.isFinite(n) ? `${numeroDaApi(valor)}%` : valor;
  if (tipo === "fator") return numeroDaApi(valor);
  if (tipo === "data") return dataBr(valor);
  if (tipo === "mes") return mesBr(valor);
  if (tipo === "inteiro") return Number.isFinite(n) ? inteiro.format(n) : valor;
  if (tipo === "dias") return Number.isFinite(n) ? `${inteiro.format(n)} dias` : valor;
  return valor;
}

// tipos que alinham à direita nas tabelas
export function ehNumero(tipo: string): boolean {
  return ["moeda", "percentual", "fator", "inteiro", "dias"].includes(tipo);
}

function nomeDaSerie(serie: string): string {
  const conhecida = Object.entries(NOME_DO_INDICE).find(([chave]) => chave === serie);
  return conhecida?.[1] ?? serie.toUpperCase();
}

// cenário 38: o mês que falta e até onde dá para fazer a conta
export function textoDaFalta(f: { serie: string; meses: string[] }): string {
  const meses = [...f.meses].sort();
  const primeiro = meses[0];
  const base = `Falta ${nomeDaSerie(f.serie)} de ${meses.map(mesNumerico).join(", ")}; o Banco Central ainda não publicou.`;
  if (primeiro === undefined) return base;
  return `${base} Use a data da conta até ${mesNumerico(mesAnterior(primeiro))}.`;
}

// 20 dígitos -> NNNNNNN-DD.AAAA.J.TR.OOOO
export function numeroCnj(n: string): string {
  const m = /^(\d{7})(\d{2})(\d{4})(\d)(\d{2})(\d{4})$/.exec(n);
  return m === null ? n : `${m[1]}-${m[2]}.${m[3]}.${m[4]}.${m[5]}.${m[6]}`;
}
