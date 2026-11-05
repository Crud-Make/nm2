import { cn } from "cn";

interface PropsDaChave {
  ligado: boolean;
  idDoNome: string;
  bloqueado: boolean;
  aoTrocar: () => void;
}

export function Chave({ ligado, idDoNome, bloqueado, aoTrocar }: PropsDaChave) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={ligado}
      aria-labelledby={idDoNome}
      disabled={bloqueado}
      onClick={aoTrocar}
      className={cn(
        "relative h-6 w-11 shrink-0 rounded-full transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-60",
        ligado ? "bg-canal-acento" : "bg-muted-foreground/40",
      )}
    >
      <span
        aria-hidden
        className={cn(
          "absolute top-0.5 left-0.5 size-5 rounded-full bg-card transition-transform", // unslop-ignore: botão do interruptor é redondo por natureza
          ligado && "translate-x-5",
        )}
      />
    </button>
  );
}
