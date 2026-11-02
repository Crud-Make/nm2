// Traços do lucide (ISC), os mesmos da lista de honorários do NM ONE. Sem a dependência.
const TRACOS = {
  busca: ["M11 3a8 8 0 1 0 0 16 8 8 0 0 0 0-16z", "m21 21-4.3-4.3"],
  chevron: ["m6 9 6 6 6-6"],
  check: ["M20 6 9 17l-5-5"],
  desfazer: ["M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8", "M3 3v5h5"],
  contrato: [
    "M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z",
    "M14 2v4a2 2 0 0 0 2 2h4",
    "M8 13h2",
    "M8 17h2",
  ],
} as const;

export function Icone({
  nome,
  className = "size-4",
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
