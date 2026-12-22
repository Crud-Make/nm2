import { CabeloCurto, Oculos } from "./partes";
import type { Desenho } from "./tipos";

const CHANEL =
  "M17.5 30 C16 17 23 12 32 12 C41 12 48 17 46.5 30 L46.5 40 Q46.5 42 44.5 42 L19.5 42 Q17.5 42 17.5 40 Z";
const FRANJA =
  "M19.4 27 C18.8 17.5 25 13.4 32 13.4 C39 13.4 45.2 17.5 44.6 27 C43.6 24.6 42.8 23.2 41.8 22.4 C36 23.6 28 23.6 22.2 22.4 C21.2 23.2 20.4 24.6 19.4 27 Z";
const TOPO =
  "M19.5 27 C18.5 17 25 13 32 13 C39 13 45.5 17 44.5 27 C42 21 37 18.5 32 18.5 C27 18.5 22 21 19.5 27 Z";
const BARBA =
  "M19.6 30 C20 39 25 43 32 43 C39 43 44 39 44.4 30 C43 34.5 40.5 36.6 37.4 37.2 C35.4 36.4 28.6 36.4 26.6 37.2 C23.5 36.6 21 34.5 19.6 30 Z";
const CACHOS: [number, number, number][] = [
  [19.5, 25, 4.4],
  [22.5, 19, 5],
  [27.5, 14.6, 5.2],
  [33.5, 13.4, 5.4],
  [39.5, 15.4, 5],
  [43.8, 20.4, 4.7],
  [45.4, 26, 3.6],
  [18.6, 29.5, 3.2],
];

export const DESENHOS_1: Desenho[] = [
  {
    id: "avatar-01",
    descricao: "cabelo chanel com franja",
    fundo: "#d6ebfb",
    pele: "#f6d5bd",
    cabelo: "#3a2418",
    roupa: "#001b7f",
    atras: ({ cabelo }) => <path d={CHANEL} fill={cabelo} />,
    frente: ({ cabelo }) => <path d={FRANJA} fill={cabelo} />,
  },
  {
    id: "avatar-02",
    descricao: "cabelo curto e óculos",
    fundo: "#fff1e6",
    pele: "#d8a07a",
    cabelo: "#1f1a17",
    roupa: "#349dff",
    frente: (cores) => (
      <>
        <CabeloCurto {...cores} />
        <Oculos />
      </>
    ),
  },
  {
    id: "avatar-03",
    descricao: "cabelo cacheado",
    fundo: "#d9f2ec",
    pele: "#8a5638",
    cabelo: "#2a1a12",
    roupa: "#0045d5",
    atras: ({ cabelo }) => (
      <g fill={cabelo}>
        <circle cx={17.4} cy={33} r={3.6} />
        <circle cx={46.6} cy={31} r={3.4} />
      </g>
    ),
    frente: ({ cabelo }) => (
      <g fill={cabelo}>
        {CACHOS.map(([x, y, r]) => (
          <circle key={`${x}-${y}`} cx={x} cy={y} r={r} />
        ))}
      </g>
    ),
  },
  {
    id: "avatar-04",
    descricao: "cabelo preso em coque",
    fundo: "#e4ebf5",
    pele: "#f1c3a1",
    cabelo: "#8a4b26",
    roupa: "#f4a261",
    frente: ({ cabelo }) => (
      <>
        <circle cx={32} cy={10.4} r={5.6} fill={cabelo} />
        <rect x={28.6} y={14} width={6.8} height={2} rx={1} fill="#001b7f" />
        <path d={TOPO} fill={cabelo} />
      </>
    ),
  },
  {
    id: "avatar-05",
    descricao: "cabelo curto e barba",
    fundo: "#cfe6ff",
    pele: "#b67a52",
    cabelo: "#2b211c",
    roupa: "#1e2b45",
    frente: (cores) => (
      <>
        <CabeloCurto {...cores} />
        <path d={BARBA} fill={cores.cabelo} />
      </>
    ),
  },
  {
    id: "avatar-06",
    descricao: "boné",
    fundo: "#fde6d3",
    pele: "#5f3a27",
    cabelo: "#16110e",
    roupa: "#0f766e",
    frente: ({ cabelo }) => (
      <>
        <path
          d="M19.6 30 C19 26 19.4 24 20.6 23 L22.6 27 Z M44.4 30 C45 26 44.6 24 43.4 23 L41.4 27 Z"
          fill={cabelo}
        />
        <path d="M19 25 C19 15.5 25 11 32 11 C39 11 45 15.5 45 25 Z" fill="#001b7f" />
        <ellipse cx={32} cy={25} rx={15.4} ry={2.6} fill="#0045d5" />
        <circle cx={32} cy={11.6} r={1.3} fill="#349dff" />
      </>
    ),
  },
];
