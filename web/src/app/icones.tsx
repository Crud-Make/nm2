// Traços do lucide (ISC), os mesmos desenhos do menu do NM ONE. Sem a dependência.
type Tag = "path" | "circle" | "rect" | "line" | "polyline";

interface Atributos {
  d?: string;
  points?: string;
  cx?: string;
  cy?: string;
  r?: string;
  x?: string;
  y?: string;
  width?: string;
  height?: string;
  rx?: string;
  x1?: string;
  y1?: string;
  x2?: string;
  y2?: string;
  fill?: string;
}

type No = readonly [Tag, Atributos];

const p = (d: string): No => ["path", { d }];
const circ = (cx: string, cy: string, r: string, fill?: string): No => [
  "circle",
  { cx, cy, r, fill },
];
const ret = (x: string, y: string, width: string, height: string, rx?: string): No => [
  "rect",
  { x, y, width, height, rx },
];
const ln = (x1: string, y1: string, x2: string, y2: string): No => ["line", { x1, y1, x2, y2 }];
const pl = (points: string): No => ["polyline", { points }];

const ARQUIVO = [
  p("M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"),
  p("M14 2v4a2 2 0 0 0 2 2h4"),
  p("M10 9H8"),
  p("M16 13H8"),
  p("M16 17H8"),
];

export const ICONE = {
  caixa: [
    pl("22 12 16 12 14 15 10 15 8 12 2 12"),
    p(
      "M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z",
    ),
  ],
  painel: [
    ret("3", "3", "7", "9", "1"),
    ret("14", "3", "7", "5", "1"),
    ret("14", "12", "7", "9", "1"),
    ret("3", "16", "7", "5", "1"),
  ],
  agenda: [
    p("M8 2v4"),
    p("M16 2v4"),
    ret("3", "4", "18", "18", "2"),
    p("M3 10h18"),
    p("M8 14h.01"),
    p("M12 14h.01"),
    p("M16 14h.01"),
    p("M8 18h.01"),
    p("M12 18h.01"),
    p("M16 18h.01"),
  ],
  chat: [
    p("M14 9a2 2 0 0 1-2 2H6l-4 4V4a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2z"),
    p("M18 9h2a2 2 0 0 1 2 2v11l-4-4h-6a2 2 0 0 1-2-2v-1"),
  ],
  controladoria: [
    p(
      "M4 20h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.93a2 2 0 0 1-1.66-.9l-.82-1.2A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13c0 1.1.9 2 2 2Z",
    ),
    p("M8 10v4"),
    p("M12 10v2"),
    p("M16 10v6"),
  ],
  processos: [
    p("m14.5 12.5-8 8a2.119 2.119 0 1 1-3-3l8-8"),
    p("m16 16 6-6"),
    p("m8 8 6-6"),
    p("m9 7 8 8"),
    p("m21 11-8-8"),
  ],
  audiencias: [
    p("M21 7.5V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h3.5"),
    p("M16 2v4"),
    p("M8 2v4"),
    p("M3 10h5"),
    p("M17.5 17.5 16 16.3V14"),
    circ("16", "16", "6"),
  ],
  producao: ARQUIVO,
  minutonm: [
    p("M12.5 22H18a2 2 0 0 0 2-2V7l-5-5H6a2 2 0 0 0-2 2v9.5"),
    p("M14 2v4a2 2 0 0 0 2 2h4"),
    p(
      "M13.378 15.626a1 1 0 1 0-3.004-3.004l-5.01 5.012a2 2 0 0 0-.506.854l-.837 2.87a.5.5 0 0 0 .62.62l2.87-.837a2 2 0 0 0 .854-.506z",
    ),
  ],
  calculos: [
    ret("4", "2", "16", "20", "2"),
    ln("8", "6", "16", "6"),
    ln("16", "14", "16", "18"),
    p("M16 10h.01"),
    p("M12 10h.01"),
    p("M8 10h.01"),
    p("M12 14h.01"),
    p("M8 14h.01"),
    p("M12 18h.01"),
    p("M8 18h.01"),
  ],
  funil: [p("M6 5v11"), p("M12 5v6"), p("M18 5v14")],
  clicknm: [p("m3 7 2 2 4-4"), p("m3 17 2 2 4-4"), p("M13 6h8"), p("M13 12h8"), p("M13 18h8")],
  marketing: [p("m3 11 18-5v12L3 14v-3z"), p("M11.6 16.8a3 3 0 1 1-5.8-1.6")],
  financeiro: [
    p(
      "M19 7V4a1 1 0 0 0-1-1H5a2 2 0 0 0 0 4h15a1 1 0 0 1 1 1v4h-3a2 2 0 0 0 0 4h3a1 1 0 0 0 1-1v-2a1 1 0 0 0-1-1",
    ),
    p("M3 5v14a2 2 0 0 0 2 2h15a1 1 0 0 0 1-1v-4"),
  ],
  bi: [p("M3 3v16a2 2 0 0 0 2 2h16"), p("m19 9-5 5-4-4-3 3")],
  equipe: [
    p("M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"),
    circ("9", "7", "4"),
    p("M22 21v-2a4 4 0 0 0-3-3.87"),
    p("M16 3.13a4 4 0 0 1 0 7.75"),
  ],
  balanca: [
    p("m16 16 3-8 3 8c-.87.65-1.92 1-3 1s-2.13-.35-3-1Z"),
    p("m2 16 3-8 3 8c-.87.65-1.92 1-3 1s-2.13-.35-3-1Z"),
    p("M7 21h10"),
    p("M12 3v18"),
    p("M3 7h2c2 0 5-1 7-2 2 1 5 2 7 2h2"),
  ],
  predio: [
    p("M6 22V4a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v18Z"),
    p("M6 12H4a2 2 0 0 0-2 2v6a2 2 0 0 0 2 2h2"),
    p("M18 9h2a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-2"),
    p("M10 6h4"),
    p("M10 10h4"),
    p("M10 14h4"),
    p("M10 18h4"),
  ],
  ok: [p("M20 6 9 17l-5-5")],
  engrenagem: [
    p(
      "M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z",
    ),
    circ("12", "12", "3"),
  ],
  sol: [
    circ("12", "12", "4"),
    p("M12 2v2"),
    p("M12 20v2"),
    p("m4.93 4.93 1.41 1.41"),
    p("m17.66 17.66 1.41 1.41"),
    p("M2 12h2"),
    p("M20 12h2"),
    p("m6.34 17.66-1.41 1.41"),
    p("m19.07 4.93-1.41 1.41"),
  ],
  lua: [p("M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z")],
  sair: [
    p("M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"),
    pl("16 17 21 12 16 7"),
    ln("21", "12", "9", "12"),
  ],
  agente: [
    ln("21", "4", "14", "4"),
    ln("10", "4", "3", "4"),
    ln("21", "12", "12", "12"),
    ln("8", "12", "3", "12"),
    ln("21", "20", "16", "20"),
    ln("12", "20", "3", "20"),
    ln("14", "2", "14", "6"),
    ln("8", "10", "8", "14"),
    ln("16", "18", "16", "22"),
  ],
  conhecimento: [
    p("M12 7v14"),
    p(
      "M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z",
    ),
  ],
  conexoes: [
    p("M17 21v-2a1 1 0 0 1-1-1v-1a2 2 0 0 1 2-2h2a2 2 0 0 1 2 2v1a1 1 0 0 1-1 1"),
    p("M19 15V6.5a1 1 0 0 0-7 0v11a1 1 0 0 1-7 0V9"),
    p("M21 21v-2h-4"),
    p("M3 5h4V3"),
    p("M7 5a1 1 0 0 1 1 1v1a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6a1 1 0 0 1 1-1V3"),
  ],
  templates: ARQUIVO,
  chaves: [
    p(
      "M2.586 17.414A2 2 0 0 0 2 18.828V21a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h1a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h.172a2 2 0 0 0 1.414-.586l.814-.814a6.5 6.5 0 1 0-4-4z",
    ),
    circ("16.5", "7.5", ".5", "currentColor"),
  ],
};

export type NomeDoIcone = keyof typeof ICONE;

function Folha({ no }: { no: No }) {
  const [tag, a] = no;
  if (tag === "circle") return <circle cx={a.cx} cy={a.cy} r={a.r} fill={a.fill} />;
  if (tag === "rect") return <rect x={a.x} y={a.y} width={a.width} height={a.height} rx={a.rx} />;
  if (tag === "line") return <line x1={a.x1} y1={a.y1} x2={a.x2} y2={a.y2} />;
  if (tag === "polyline") return <polyline points={a.points} />;
  return <path d={a.d} />;
}

export function Icone({
  nome,
  classe = "size-4 shrink-0",
}: {
  nome: NomeDoIcone;
  classe?: string;
}) {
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
      {ICONE[nome].map((no, indice) => (
        <Folha key={`${no[0]}-${indice}`} no={no} />
      ))}
    </svg>
  );
}

// painel lateral: aberto mostra a seta para recolher, fechado a seta para abrir
export function IconePainel({ aberto }: { aberto: boolean }) {
  return (
    <svg
      viewBox="0 0 24 24"
      className="size-4.5"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      <rect x="3" y="4" width="18" height="16" rx="3" />
      <path d="M9 4v16" />
      <path d={aberto ? "M15.5 10 13.5 12l2 2" : "M13.5 10l2 2-2 2"} />
    </svg>
  );
}
