// ícones de traço do chat (mesmo desenho do lucide: 24x24, traço 2)
const ICONES = {
  clipe: [
    "m16 6-8.414 8.586a2 2 0 0 0 2.829 2.829l8.414-8.586a4 4 0 1 0-5.657-5.657l-8.379 8.551a6 6 0 1 0 8.485 8.485l8.379-8.551",
  ],
  arroba: [
    "M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8Z",
    "M16 8v5a3 3 0 0 0 6 0v-1a10 10 0 1 0-4 8",
  ],
  microfone: [
    "M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z",
    "M19 10v2a7 7 0 0 1-14 0v-2",
    "M12 19v3",
  ],
  enviar: ["m22 2-7 20-4-9-9-4Z", "M22 2 11 13"],
  sorriso: [
    "M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20Z",
    "M8 14s1.5 2 4 2 4-2 4-2",
    "M9 9h.01",
    "M15 9h.01",
  ],
  responder: ["m9 17-5-5 5-5", "M20 18v-2a4 4 0 0 0-4-4H4"],
  copiar: ["M8 8h12v12H8z", "M4 16V4h12"],
  ok: ["M20 6 9 17l-5-5"],
  tarefa: [
    "m9 11 3 3L22 4",
    "M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11",
  ],
  altoFalante: [
    "M11 5 6 9H2v6h4l5 4V5Z",
    "M15.54 8.46a5 5 0 0 1 0 7.07",
    "M19.07 4.93a10 10 0 0 1 0 14.14",
  ],
  parar: ["M6 6h12v12H6z"],
  gostei: [
    "M7 10v12",
    "M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2a3.13 3.13 0 0 1 3 3.88Z",
  ],
  naoGostei: [
    "M17 14V2",
    "M9 18.12 10 14H4.17a2 2 0 0 1-1.92-2.56l2.33-8A2 2 0 0 1 6.5 2H20a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-2.76a2 2 0 0 0-1.79 1.11L12 22a3.13 3.13 0 0 1-3-3.88Z",
  ],
} as const;

export type NomeDoIconeChat = keyof typeof ICONES;

export function IconeChat({
  nome,
  classe = "size-4",
}: {
  nome: NomeDoIconeChat;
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
      aria-hidden="true"
    >
      {ICONES[nome].map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}
