import { CabeloCurto, Oculos } from "./partes";
import type { Desenho } from "./tipos";

const LONGO =
  "M17 30 C15.5 16 23.5 11.5 32 11.5 C40.5 11.5 48.5 16 47 30 L48 50 C44 52 40.5 50.5 39.5 48 L24.5 48 C23.5 50.5 20 52 16 50 Z";
const LADO =
  "M19.5 28 C18.5 17 25 12.5 32 12.5 C39 12.5 45.5 16.5 44.5 28 C43 22 39.5 19 33.5 18.6 C30 21.4 25 23.4 19.5 28 Z";
const TOPO =
  "M19.5 27 C18.5 17 25 13 32 13 C39 13 45.5 17 44.5 27 C42 21 37 18.5 32 18.5 C27 18.5 22 21 19.5 27 Z";
const RISCA =
  "M31.4 13 C24.5 13 18.8 17.5 19.5 28 C21 22 25.6 19.2 31.4 18.6 Z M32.6 13 C39.5 13 45.2 17.5 44.5 28 C43 22 38.4 19.2 32.6 18.6 Z";
const BIGODE =
  "M27.8 33.6 C29.8 32.2 31.3 32.8 32 33.4 C32.7 32.8 34.2 32.2 36.2 33.6 C34.8 34.9 33.1 34.7 32 34.1 C30.9 34.7 29.2 34.9 27.8 33.6 Z";
const TRANCA = [34, 38.5, 43, 47.5];

function Tranca({ x, cor, laco }: { x: number; cor: string; laco: string }) {
  return (
    <g>
      {TRANCA.map((y) => (
        <ellipse key={y} cx={x} cy={y} rx={2.8} ry={2.6} fill={cor} />
      ))}
      <circle cx={x} cy={50.6} r={1.3} fill={laco} />
    </g>
  );
}

export const DESENHOS_2: Desenho[] = [
  {
    id: "avatar-07",
    descricao: "cabelo comprido com laço",
    fundo: "#e0f2fe",
    pele: "#f6d5bd",
    cabelo: "#c98b4a",
    roupa: "#349dff",
    atras: ({ cabelo }) => <path d={LONGO} fill={cabelo} />,
    frente: ({ cabelo }) => (
      <>
        <path d={LADO} fill={cabelo} />
        <path d="M41.6 15.2 L37 12 L37.6 18.6 Z M41.6 15.2 L46.2 12 L45.6 18.6 Z" fill="#f4a261" />
        <circle cx={41.6} cy={15.2} r={1.6} fill="#e48a45" />
      </>
    ),
  },
  {
    id: "avatar-08",
    descricao: "cabelo black power com faixa",
    fundo: "#fff1e6",
    pele: "#5f3a27",
    cabelo: "#1b1310",
    roupa: "#001b7f",
    atras: ({ cabelo }) => <circle cx={32} cy={21} r={17} fill={cabelo} />,
    frente: ({ cabelo }) => (
      <>
        <path d={TOPO} fill={cabelo} />
        <path
          d="M19.8 22.6 Q32 14.6 44.2 22.6"
          fill="none"
          stroke="#9dd5fa"
          strokeWidth={2.6}
          strokeLinecap="round"
        />
      </>
    ),
  },
  {
    id: "avatar-09",
    descricao: "cabelo raspado e fone",
    fundo: "#d9f2ec",
    pele: "#d8a07a",
    cabelo: "#4a3426",
    roupa: "#0045d5",
    frente: ({ cabelo }) => (
      <>
        <path d={TOPO} fill={cabelo} opacity={0.85} />
        <path
          d="M17.6 29 C16.4 13 47.6 13 46.4 29"
          fill="none"
          stroke="#1d2433"
          strokeWidth={2.4}
        />
        <rect x={14.6} y={24.6} width={6.4} height={9.4} rx={3} fill="#001b7f" />
        <rect x={43} y={24.6} width={6.4} height={9.4} rx={3} fill="#001b7f" />
      </>
    ),
  },
  {
    id: "avatar-10",
    descricao: "rabo de cavalo e brinco",
    fundo: "#e4ebf5",
    pele: "#b67a52",
    cabelo: "#2f2019",
    roupa: "#0f766e",
    atras: ({ cabelo }) => (
      <path d="M41 15 C52 14 55.5 30 49.5 42 C47.5 35 46.5 26 41.5 22 Z" fill={cabelo} />
    ),
    frente: ({ cabelo }) => (
      <>
        <path d={LADO} fill={cabelo} />
        <circle cx={19.5} cy={33.4} r={1.2} fill="#d4a72c" />
        <circle cx={44.5} cy={33.4} r={1.2} fill="#d4a72c" />
      </>
    ),
  },
  {
    id: "avatar-11",
    descricao: "duas tranças",
    fundo: "#cfe6ff",
    pele: "#8a5638",
    cabelo: "#16110e",
    roupa: "#f4a261",
    atras: ({ cabelo }) => (
      <>
        <Tranca x={17.4} cor={cabelo} laco="#001b7f" />
        <Tranca x={46.6} cor={cabelo} laco="#001b7f" />
      </>
    ),
    frente: ({ cabelo }) => <path d={RISCA} fill={cabelo} />,
  },
  {
    id: "avatar-12",
    descricao: "cabelo grisalho, óculos redondos e bigode",
    fundo: "#eef2f6",
    pele: "#f1c3a1",
    cabelo: "#aab3bf",
    roupa: "#001b7f",
    frente: (cores) => (
      <>
        <CabeloCurto {...cores} />
        <Oculos redondos cor="#3b4456" />
        <path d={BIGODE} fill={cores.cabelo} />
      </>
    ),
  },
];
