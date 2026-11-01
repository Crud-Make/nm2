const TRACOS = {
  play: ["m6 3 14 9-14 9V3z"],
  concluir: ["M21.8 10A10 10 0 1 1 17 3.3", "m9 11 3 3L22 4"],
  ajuda: ["M11 12h2a2 2 0 1 0-2-2", "M12 17h.01", "M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20"],
  observacao: [
    "M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z",
    "M12 7v6",
    "M9 10h6",
  ],
  chevron: ["m6 9 6 6 6-6"],
  lista: ["M8 6h13", "M8 12h13", "M8 18h13", "M3 6h.01", "M3 12h.01", "M3 18h.01"],
} as const;

export function Icone({
  nome,
  className = "h-4 w-4",
}: {
  nome: keyof typeof TRACOS;
  className?: string;
}) {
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
      {TRACOS[nome].map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}
