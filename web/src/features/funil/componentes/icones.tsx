const TRACOS = {
  busca: ["M11 3a8 8 0 1 0 0 16 8 8 0 0 0 0-16z", "m21 21-4.3-4.3"],
  conversa: ["M7.9 20A9 9 0 1 0 4 16.1L2 22Z"],
  mais: ["M5 12h.01", "M12 12h.01", "M19 12h.01"],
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
