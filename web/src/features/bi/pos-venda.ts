import type { NovoContato } from "./api/pos-venda";

export type Motivo = NovoContato["motivo"];
export type Canal = NonNullable<NovoContato["canal"]>;

export const MOTIVO: Record<Motivo, string> = {
  aniversario: "Aniversário",
  beneficio: "Acompanhamento do benefício",
  marco: "Marco do caso",
  outro: "Outro motivo",
};

export const CANAL: Record<Canal, string> = {
  whatsapp: "WhatsApp",
  ligacao: "Ligação",
  presencial: "Presencial",
  outro: "Outro",
};

export function rotuloDe<T extends string>(tabela: Record<T, string>, valor: string): string {
  return (tabela as Record<string, string>)[valor] ?? valor;
}

// "2026-09-01" escrita à mão: new Date() leria em UTC e voltaria um dia no fuso de Brasília
export function dataLonga(iso: string): string {
  const [ano, mes, dia] = iso.slice(0, 10).split("-");
  return `${dia}/${mes}/${ano}`;
}

export function quandoEmPalavras(dias: number): string {
  if (dias === 0) return "hoje";
  if (dias === 1) return "amanhã";
  if (dias === -1) return "ontem";
  if (dias > 1) return `em ${dias} dias`;
  return `há ${Math.abs(dias)} dias`;
}

// "LUCIANA SANTANA" vira "Luciana": o cadastro guarda tudo em caixa alta
export function primeiroNome(nome: string): string {
  const p = nome.trim().split(/\s+/)[0] ?? "";
  return p.charAt(0).toUpperCase() + p.slice(1).toLowerCase();
}

// texto fixo por motivo, sem IA, tratamento "você" (spec 039, item 20; usePosVenda.ts:162-206 do NM ONE)
export function mensagemSugerida(motivo: Motivo, nome: string): string {
  const p = primeiroNome(nome);
  if (motivo === "aniversario")
    return (
      `Oi, ${p}! Aqui é do escritório. Passando só para desejar um feliz aniversário, ` +
      "que seja um ano muito bom. Qualquer coisa que precisar, é só chamar."
    );
  if (motivo === "beneficio")
    return (
      `Oi, ${p}! Aqui é do escritório. Passando para saber se está tudo certo com o benefício: ` +
      "o pagamento está caindo direitinho e o valor está correto? " +
      "Se tiver qualquer coisa estranha, me avisa que a gente olha."
    );
  if (motivo === "marco")
    return (
      `Oi, ${p}! Aqui é do escritório. Faz mais um ano que o seu benefício foi concedido. ` +
      "Passando para saber se está tudo certo e para conversar sobre a possibilidade de revisão, se tiver interesse."
    );
  return `Oi, ${p}! Aqui é do escritório. Tudo bem por aí?`;
}
