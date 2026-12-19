import type { components } from "@/api/esquema";

import type { NomeDoIcone } from "./componentes/icones";

export type Area = components["schemas"]["AreaCliente"];
export type Status = components["schemas"]["StatusCliente"];
export type Cor = components["schemas"]["CorCliente"];

interface EstiloDaArea {
  rotulo: string;
  texto: string;
  trilho: string;
  fundo: string;
  icone: NomeDoIcone;
}

// cor e ícone fixos por área, iguais ao NM ONE (useClientes.ts:37-55); classes literais para o Tailwind achar
export const AREAS: Record<string, EstiloDaArea | undefined> = {
  civel: {
    rotulo: "Cível",
    texto: "text-emerald-600 dark:text-emerald-400",
    trilho: "bg-emerald-500",
    fundo: "bg-emerald-600",
    icone: "balanca",
  },
  criminal: {
    rotulo: "Criminal",
    texto: "text-red-600 dark:text-red-400",
    trilho: "bg-red-500",
    fundo: "bg-red-600",
    icone: "escudo",
  },
  trabalhista: {
    rotulo: "Trabalhista",
    texto: "text-orange-600 dark:text-orange-400",
    trilho: "bg-orange-500",
    fundo: "bg-orange-600",
    icone: "maleta",
  },
  previdenciario: {
    rotulo: "Previdenciário",
    texto: "text-sky-600 dark:text-sky-400",
    trilho: "bg-sky-500",
    fundo: "bg-sky-600",
    icone: "instituicao",
  },
  administrativo: {
    rotulo: "Administrativo",
    texto: "text-purple-600 dark:text-purple-400", // unslop-ignore: tela igual ao NM ONE (decisão 015)
    trilho: "bg-purple-500", // unslop-ignore: tela igual ao NM ONE (decisão 015)
    fundo: "bg-purple-600", // unslop-ignore: tela igual ao NM ONE (decisão 015)
    icone: "predio",
  },
  consultoria_juridica: {
    rotulo: "Consultoria Jurídica",
    texto: "text-slate-600 dark:text-slate-300",
    trilho: "bg-slate-500",
    fundo: "bg-slate-600",
    icone: "livro",
  },
};

// área própria do escritório (fora das 6 padrão) sai neutra, com a chave como rótulo
export function estiloDaArea(area: Area): EstiloDaArea {
  return (
    AREAS[area] ?? {
      rotulo: area,
      texto: "text-muted-foreground",
      trilho: "bg-muted-foreground/40",
      fundo: "bg-muted-foreground",
      icone: "livro",
    }
  );
}

type CorDaPasta = Pick<EstiloDaArea, "texto" | "trilho" | "fundo"> & {
  rotulo: string;
};

// paleta de 8 da pasta do cliente (spec 074, cenários 3 e 7); classes literais para o Tailwind achar
export const CORES: Record<Cor, CorDaPasta> = {
  azul: {
    rotulo: "Azul",
    texto: "text-sky-600 dark:text-sky-400",
    trilho: "bg-sky-500",
    fundo: "bg-sky-600",
  },
  verde: {
    rotulo: "Verde",
    texto: "text-emerald-600 dark:text-emerald-400",
    trilho: "bg-emerald-500",
    fundo: "bg-emerald-600",
  },
  roxo: {
    rotulo: "Roxo",
    texto: "text-purple-600 dark:text-purple-400", // unslop-ignore: cor que o escritório escolhe para o cliente (spec 074)
    trilho: "bg-purple-500", // unslop-ignore: cor que o escritório escolhe para o cliente (spec 074)
    fundo: "bg-purple-600", // unslop-ignore: cor que o escritório escolhe para o cliente (spec 074)
  },
  laranja: {
    rotulo: "Laranja",
    texto: "text-orange-600 dark:text-orange-400",
    trilho: "bg-orange-500",
    fundo: "bg-orange-600",
  },
  vermelho: {
    rotulo: "Vermelho",
    texto: "text-red-600 dark:text-red-400",
    trilho: "bg-red-500",
    fundo: "bg-red-600",
  },
  rosa: {
    rotulo: "Rosa",
    texto: "text-pink-600 dark:text-pink-400",
    trilho: "bg-pink-500",
    fundo: "bg-pink-600",
  },
  amarelo: {
    rotulo: "Amarelo",
    texto: "text-amber-600 dark:text-amber-400",
    trilho: "bg-amber-500",
    fundo: "bg-amber-500",
  },
  cinza: {
    rotulo: "Cinza",
    texto: "text-slate-600 dark:text-slate-300",
    trilho: "bg-slate-500",
    fundo: "bg-slate-600",
  },
};

export const LISTA_DE_CORES = Object.keys(CORES) as Cor[];

// a cor do cliente manda no ícone, no avatar e na pasta da lista; sem cor, vale a da área (cenário 7)
export function estiloDaPasta(pasta: { area: Area; cor?: Cor }): EstiloDaArea {
  const area = estiloDaArea(pasta.area);
  if (pasta.cor === undefined) return area;
  const { texto, trilho, fundo } = CORES[pasta.cor];
  return { ...area, texto, trilho, fundo };
}

interface EstiloDoStatus {
  rotulo: string;
  disco: string;
  icone: NomeDoIcone;
}

const VERMELHO = "bg-destructive text-white";
const AZUL = "bg-primary text-primary-foreground";
const AMARELO = "bg-atencao text-white";
const VERDE = "bg-emerald-600 text-white";
const CINZA =
  "bg-transparent text-muted-foreground ring-1 ring-inset ring-muted-foreground/40";

// 6 etapas em 5 grupos de cor (spec 031, cenário 8; NM ONE status-cliente.ts:9-75)
export const STATUS: Record<Status, EstiloDoStatus> = {
  falta_documento: {
    rotulo: "Falta documento",
    disco: VERMELHO,
    icone: "arquivoAlerta",
  },
  em_andamento: { rotulo: "Em andamento", disco: AZUL, icone: "caneta" },
  pronto_para_protocolo: {
    rotulo: "Pronto para protocolo",
    disco: AZUL,
    icone: "enviar",
  },
  feito_protocolo: {
    rotulo: "Feito protocolo",
    disco: AMARELO,
    icone: "martelo",
  },
  concluido: { rotulo: "Concluído", disco: VERDE, icone: "ok" },
  acompanhar: { rotulo: "Acompanhar", disco: CINZA, icone: "ampulheta" },
};

export const LISTA_DE_STATUS = Object.keys(STATUS) as Status[];

// status fora da lista vira "falta documento" sem quebrar a linha (cenário 8)
export function estiloDoStatus(status: string): EstiloDoStatus {
  return STATUS[status as Status] ?? STATUS.falta_documento;
}

export function iniciais(nome: string) {
  return nome
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((parte) => parte[0])
    .join("")
    .toUpperCase();
}

export function formatarDocumento(digitos: string | undefined) {
  if (digitos === undefined || digitos === "") return "CPF não informado";
  if (digitos.length === 11)
    return digitos.replace(/(\d{3})(\d{3})(\d{3})(\d{2})/, "$1.$2.$3-$4");
  if (digitos.length === 14) {
    return digitos.replace(
      /(\d{2})(\d{3})(\d{3})(\d{4})(\d{2})/,
      "$1.$2.$3/$4-$5",
    );
  }
  return digitos;
}

export type Urgencia = components["schemas"]["UrgenciaCliente"];

// 4 níveis, iguais ao NM ONE (useClientes.ts:83-91); na pasta aparece como "Prioridade" (spec 074)
export const URGENCIAS: Record<Urgencia, { rotulo: string; texto: string }> = {
  sem_pressa: { rotulo: "Sem pressa", texto: "text-muted-foreground" },
  normal: { rotulo: "Normal", texto: "text-foreground" },
  alta: { rotulo: "Alta", texto: "text-atencao" },
  urgente: { rotulo: "Urgente", texto: "text-destructive" },
};
export const LISTA_DE_URGENCIAS = Object.keys(URGENCIAS) as Urgencia[];
