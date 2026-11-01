// Traços do lucide (ISC), os mesmos ícones da tela do NM ONE. Sem a dependência.
const TRACOS = {
  mais: ["M5 12h14", "M12 5v14"],
  esquerda: ["m15 18-6-6 6-6"],
  direita: ["m9 18 6-6-6-6"],
  voltar: ["m12 19-7-7 7-7", "M19 12H5"],
  lixeira: [
    "M3 6h18",
    "M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6",
    "M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2",
  ],
  observacao: [
    "M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z",
    "M12 7v6",
    "M9 10h6",
  ],
  externo: ["M15 3h6v6", "M10 14 21 3", "M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"],
  busca: ["M11 3a8 8 0 1 0 0 16 8 8 0 0 0 0-16z", "m21 21-4.3-4.3"],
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
