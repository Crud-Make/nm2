// o valor vem como JSON sem tipo (ValorCampo.valor): cada leitura confere o formato e cai no vazio

export const comoTexto = (v: unknown) => (typeof v === "string" ? v : "");

export const comoNumero = (v: unknown) =>
  typeof v === "number" && Number.isFinite(v) ? v : undefined;

export const comoIds = (v: unknown): string[] =>
  Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : [];

// relação: a tarefa de espaço privado que a pessoa não vê vem {semAcesso: true}; o servidor a guarda ao regravar
export const ocultasEm = (v: unknown): number =>
  Array.isArray(v)
    ? v.filter((x) => typeof x === "object" && x !== null && "semAcesso" in x).length
    : 0;

export interface ValorData {
  data: string;
  comHora: boolean;
}

export function comoData(v: unknown): ValorData | undefined {
  if (typeof v !== "object" || v === null || !("data" in v) || typeof v.data !== "string") {
    return undefined;
  }
  return { data: v.data, comHora: "comHora" in v && v.comHora === true };
}

export interface ValorLocal {
  endereco: string;
  lat?: number;
  lng?: number;
}

export function comoLocal(v: unknown): ValorLocal | undefined {
  if (typeof v !== "object" || v === null || !("endereco" in v)) return undefined;
  if (typeof v.endereco !== "string") return undefined;
  const lat = "lat" in v ? comoNumero(v.lat) : undefined;
  const lng = "lng" in v ? comoNumero(v.lng) : undefined;
  return lat === undefined || lng === undefined
    ? { endereco: v.endereco }
    : { endereco: v.endereco, lat, lng };
}

// número escrito no jeito brasileiro: ponto separa milhar, vírgula separa decimal
export function lerNumeroBr(texto: string): number | undefined {
  const limpo = texto
    .replace(/[^\d,.-]/g, "")
    .replace(/\./g, "")
    .replace(",", ".");
  if (!/^-?\d+(\.\d+)?$/.test(limpo)) return undefined;
  return Number(limpo);
}

export function arredondar(n: number, casas: number) {
  const fator = 10 ** casas;
  return Math.round(n * fator) / fator;
}

export function formatarNumero(n: number, casas: number) {
  return new Intl.NumberFormat("pt-BR", {
    minimumFractionDigits: casas,
    maximumFractionDigits: casas,
  }).format(n);
}

export function formatarMoeda(centavos: number, moeda: string) {
  return new Intl.NumberFormat("pt-BR", { style: "currency", currency: moeda }).format(
    centavos / 100,
  );
}

// valor em centavos, inteiro, como o contrato guarda
export function centavosDe(texto: string): number | undefined {
  const n = lerNumeroBr(texto);
  return n === undefined ? undefined : Math.round(n * 100);
}

// o servidor pede + e 8 a 15 dígitos: tira só os separadores que a pessoa digitou
export const telefoneLimpo = (texto: string) => texto.replace(/[\s().-]/g, "");
