/*
 * Traços do lucide (ISC), como os do menu (src/app/icones.tsx), sem a dependência: os ícones dos
 * blocos da coluna "Parâmetros do cálculo" e dos botões do rodapé dela.
 */
const RETANGULO = "M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z";

const TRACOS = {
  // file-text
  documento: [
    "M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z",
    "M14 2v4a2 2 0 0 0 2 2h4",
    "M10 9H8",
    "M16 13H8",
    "M16 17H8",
  ],
  // list-checks
  pedidos: ["m3 7 2 2 4-4", "m3 17 2 2 4-4", "M13 6h8", "M13 12h8", "M13 18h8"],
  // calendar
  calendario: ["M8 2v4", "M16 2v4", RETANGULO, "M3 10h18"],
  // percent
  percentual: [
    "M19 5 5 19",
    "M6.5 4a2.5 2.5 0 1 1 0 5 2.5 2.5 0 0 1 0-5z",
    "M17.5 15a2.5 2.5 0 1 1 0 5 2.5 2.5 0 0 1 0-5z",
  ],
  // scale
  balanca: [
    "m16 16 3-8 3 8c-.87.65-1.92 1-3 1s-2.13-.35-3-1Z",
    "m2 16 3-8 3 8c-.87.65-1.92 1-3 1s-2.13-.35-3-1Z",
    "M7 21h10",
    "M12 3v18",
    "M3 7h2c2 0 5-1 7-2 2 1 5 2 7 2h2",
  ],
  // calculator
  calcular: [
    "M6 2h12a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2z",
    "M8 6h8",
    "M16 14v4",
    "M16 10h.01",
    "M12 10h.01",
    "M8 10h.01",
    "M12 14h.01",
    "M8 14h.01",
    "M12 18h.01",
    "M8 18h.01",
  ],
  // save
  salvar: [
    "M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z",
    "M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7",
    "M7 3v4a1 1 0 0 0 1 1h7",
  ],
  // chevron-down
  seta: ["m6 9 6 6 6-6"],
} as const;

export type IconeDoParametro = keyof typeof TRACOS;

type Props = { nome: IconeDoParametro; classe?: string };

export function IconeParametro({ nome, classe = "size-4 shrink-0" }: Props) {
  return (
    <svg
      viewBox="0 0 24 24"
      className={classe}
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      {TRACOS[nome].map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}

// o ícone do bloco pela chave do grupo do catálogo (api/internal/calculo/*/definicao.go); o que
// não se reconhece fica com o documento
const POR_GRUPO: Record<string, IconeDoParametro> = {
  processo: "documento",
  contrato: "documento",
  lancamentos: "calendario",
  parametros: "pedidos",
  pedidos: "pedidos",
  criterios: "percentual",
  liquidacao: "percentual",
  execucao: "balanca",
  marcos: "balanca",
};

export function iconeDoGrupo(chave: string): IconeDoParametro {
  return POR_GRUPO[chave] ?? "documento";
}
