import { cn } from "cn";

// marca "Fase 2" do NM ONE: o que ainda não existe aparece como tal, nunca com conteúdo inventado
export function SeloFaseDois({ className }: { className?: string }) {
  return (
    <span
      className={cn("rounded border px-1 text-[10px] leading-4 text-muted-foreground", className)}
    >
      Fase 2
    </span>
  );
}

export function CartaoFaseDois({ titulo, texto }: { titulo: string; texto: string }) {
  return (
    <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed px-6 py-12 text-center">
      <p className="font-medium">{titulo}</p>
      <p className="max-w-sm text-sm text-muted-foreground">{texto}</p>
      <SeloFaseDois className="mt-1 text-xs" />
    </div>
  );
}
