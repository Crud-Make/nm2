import type { FichaProcesso, Movimentacao } from "../tipos";

// exemplos do modo mock e dos testes; nomes e números com cara de exemplo

// DD pelo módulo 97 da Resolução CNJ 65/2008: N AAAA J TR OOOO DD mod 97 = 1
export function digitoDoCnj(n: string, ano: string, j: string, tr: string, origem: string): string {
  const resto = BigInt(`${n}${ano}${j}${tr}${origem}00`) % 97n;
  return String(98n - resto).padStart(2, "0");
}

export function cnjValido(digitos: string): boolean {
  const m = /^(\d{7})(\d{2})(\d{4})(\d)(\d{2})(\d{4})$/.exec(digitos);
  if (m === null) return false;
  const [, n = "", dd, ano = "", j = "", tr = "", origem = ""] = m;
  return digitoDoCnj(n, ano, j, tr, origem) === dd;
}

export function montarCnj(n: string, ano: string, j: string, tr: string, origem: string): string {
  return `${n}${digitoDoCnj(n, ano, j, tr, origem)}${ano}${j}${tr}${origem}`;
}

const UM = { id: "20000000-0000-4000-8000-000000000001", nome: "Cliente Exemplo Um" };
const DOIS = { id: "20000000-0000-4000-8000-000000000002", nome: "Cliente Exemplo Dois" };

export const contatosDeExemplo = [
  { ...UM, canal: "whatsapp" as const },
  { ...DOIS, canal: "instagram" as const },
];

function id(prefixo: string, n: number): string {
  return `${prefixo}-0000-4000-8000-${String(n).padStart(12, "0")}`;
}

function movimentacao(processoId: string, n: number, extra: Partial<Movimentacao>): Movimentacao {
  return {
    id: id("40000000", n),
    processoId,
    numeroCnj: "",
    origem: "email",
    recebidoEm: "2026-10-20T13:00:00Z",
    dataMovimento: "2026-10-20",
    ...extra,
  };
}

function fichaComPrazo(): FichaProcesso {
  const um = id("30000000", 1);
  return {
    id: um,
    numeroCnj: montarCnj("0001234", "2026", "5", "05", "0001"),
    tribunal: "TRT da 5ª Região",
    cliente: UM,
    ligadoPor: "agente_cpf",
    area: "Trabalhista",
    parteContraria: "Empresa Exemplo Ltda",
    situacao: "ativo",
    segredoJustica: false,
    ultimaMovimentacao: "2026-10-20",
    diasParado: 8,
    proximoPrazo: "2026-11-10",
    linhaDoTempo: [
      movimentacao(um, 1, {
        assunto: "Intimação: exemplo",
        remetente: "exemplo@tribunal.jus.br",
        texto: "Fica a parte intimada para se manifestar no prazo de 15 dias.",
        leitura: {
          situacao: "lida",
          tipo: "intimacao",
          resumoEquipe: "Intimação para manifestação em 15 dias úteis.",
          resumoCliente: "O juiz pediu uma manifestação; o advogado está cuidando.",
          editadaPelaEquipe: false,
          avisadaEm: "2026-10-20T14:30:00Z",
        },
        prazo: { id: id("50000000", 1), dias: 15, corrido: false, dataLimite: "2026-11-10" },
      }),
      movimentacao(um, 2, {
        origem: "manual",
        dataMovimento: "2026-09-02",
        recebidoEm: "2026-09-02T15:00:00Z",
        texto: "Juntada de documento de exemplo.",
      }),
    ],
  };
}

function fichaSemCliente(): FichaProcesso {
  const dois = id("30000000", 2);
  return {
    id: dois,
    numeroCnj: montarCnj("0005678", "2025", "8", "05", "0001"),
    tribunal: "TJ da Bahia",
    ligadoPor: "ninguem",
    situacao: "ativo",
    segredoJustica: true,
    ultimaMovimentacao: "2026-08-01",
    diasParado: 88,
    linhaDoTempo: [
      movimentacao(dois, 3, {
        dataMovimento: "2026-08-01",
        assunto: "Movimentação de exemplo",
        remetente: "exemplo@tribunal.jus.br",
        texto: "Texto de exemplo que não deu para entender.",
        leitura: { situacao: "a_conferir", editadaPelaEquipe: false },
      }),
    ],
  };
}

export function criarFichas(): FichaProcesso[] {
  return [fichaComPrazo(), fichaSemCliente()].map((f) => ({
    ...f,
    linhaDoTempo: f.linhaDoTempo.map((m) => ({ ...m, numeroCnj: f.numeroCnj })),
  }));
}
