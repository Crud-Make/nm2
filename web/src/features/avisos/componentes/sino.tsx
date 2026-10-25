import { useContagemDeAvisos } from "../api/avisos";
import { numeroDoSino } from "../formatacao";

const CONTADOR =
  "absolute -top-0.5 -right-0.5 min-w-[18px] rounded-full bg-destructive px-1 text-[11px] leading-[18px] font-semibold text-white tabular-nums"; // unslop-ignore: contador do sino é pílula por definição

// erro no polling: fica o último número, sem alarme (spec 013, "Falhas")
export function Sino({ aoAbrir }: { aoAbrir: () => void }) {
  const numero = numeroDoSino(useContagemDeAvisos().data);
  return (
    <button
      type="button"
      onClick={aoAbrir}
      aria-label={numero === undefined ? "Avisos" : `Avisos: ${numero} abertos`}
      className="relative grid size-9 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
    >
      <svg
        aria-hidden
        viewBox="0 0 24 24"
        className="size-5"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
        <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
      </svg>
      {numero !== undefined && <span className={CONTADOR}>{numero}</span>}
    </button>
  );
}
