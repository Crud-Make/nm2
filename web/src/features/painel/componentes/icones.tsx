// Traços do lucide (ISC), os mesmos ícones do Meu Painel do NM ONE. Sem a dependência.
const TRACOS = {
  carteira: [
    "M19 7V4a1 1 0 0 0-1-1H5a2 2 0 0 0 0 4h15a1 1 0 0 1 1 1v4h-3a2 2 0 0 0 0 4h3a1 1 0 0 0 1-1v-2a1 1 0 0 0-1-1",
    "M3 5v14a2 2 0 0 0 2 2h15a1 1 0 0 0 1-1v-4",
  ],
  recibo: [
    "M4 2v20l2-1 2 1 2-1 2 1 2-1 2 1 2-1 2 1V2l-2 1-2-1-2 1-2-1-2 1-2-1-2 1Z",
    "M14 8H8",
    "M16 12H8",
    "M13 16H8",
  ],
  pessoa: ["M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2", "M19 8v6", "M22 11h-6"],
  alerta: [
    "m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3",
    "M12 9v4",
    "M12 17h.01",
  ],
  alvo: ["M12 12h.01"],
  funil: ["M8 7v7", "M12 7v4", "M16 7v9"],
  calendario: ["M16 2v4", "M8 2v4", "M3 10h5", "M16 14v2l1 1"],
  seta: ["M5 12h14", "m12 5 7 7-7 7"],
  sobe: ["M16 7h6v6", "m22 7-8.5 8.5-5-5L2 17"],
  desce: ["M16 17h6v-6", "m22 17-8.5-8.5-5 5L2 7"],
  certo: ["M21.8 10A10 10 0 1 1 17 3.34", "m9 11 3 3L22 4"],
  relogio: ["M12 6v6l4 2"],
  esquerda: ["m15 18-6-6 6-6"],
  direita: ["m9 18 6-6-6-6"],
  mais: ["M5 12h14", "M12 5v14"],
  video: [
    "m16 13 5.2 3.5a.5.5 0 0 0 .8-.4V7.9a.5.5 0 0 0-.8-.4L16 11",
    "M2 8a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2Z",
  ],
  documento: [
    "M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z",
    "M14 2v4a2 2 0 0 0 2 2h4",
    "M16 13H8",
    "M16 17H8",
    "M10 9H8",
  ],
  tarefa: [
    "M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2",
    "M9 2h6a1 1 0 0 1 1 1v2a1 1 0 0 1-1 1H9a1 1 0 0 1-1-1V3a1 1 0 0 1 1-1Z",
    "m9 14 2 2 4-4",
  ],
  local: ["M20 10c0 5-5.5 10.2-7.4 11.8a1 1 0 0 1-1.2 0C9.5 20.2 4 15 4 10a8 8 0 0 1 16 0"],
} as const;

const CIRCULOS: Partial<Record<NomeDoIcone, readonly (readonly [string, string, string])[]>> = {
  pessoa: [["9", "7", "4"]],
  alvo: [
    ["12", "12", "10"],
    ["12", "12", "6"],
    ["12", "12", "2"],
  ],
  funil: [],
  calendario: [["16", "16", "6"]],
  relogio: [["12", "12", "10"]],
  local: [["12", "10", "3"]],
};

export type NomeDoIcone = keyof typeof TRACOS;

export function Icone({ nome, className = "size-4" }: { nome: NomeDoIcone; className?: string }) {
  return (
    <svg
      aria-hidden
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      {nome === "funil" && <rect x="3" y="3" width="18" height="18" rx="2" />}
      {nome === "calendario" && <rect x="3" y="4" width="12" height="16" rx="2" />}
      {(CIRCULOS[nome] ?? []).map(([cx, cy, r]) => (
        <circle key={`${cx}-${r}`} cx={cx} cy={cy} r={r} />
      ))}
      {TRACOS[nome].map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}
