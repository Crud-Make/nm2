import { useEffect, type ReactNode } from "react";

interface Props {
  titulo: string;
  aoFechar: () => void;
  children: ReactNode;
  larga?: boolean;
}

// janela sobre a tela, como o Dialog do NM ONE; Esc e o fundo fecham
export function Janela({ titulo, aoFechar, children, larga = false }: Props) {
  useEffect(() => {
    const tecla = (e: KeyboardEvent) => {
      if (e.key === "Escape") aoFechar();
    };
    window.addEventListener("keydown", tecla);
    return () => window.removeEventListener("keydown", tecla);
  }, [aoFechar]);
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 print:static print:block print:p-0">
      <div
        aria-hidden
        className="absolute inset-0 bg-foreground/40 print:hidden"
        onClick={aoFechar}
      />
      <div
        role="dialog"
        aria-modal="true"
        aria-label={titulo}
        className={`relative max-h-[90vh] w-full overflow-y-auto rounded-lg border bg-card p-6 shadow-flutuante print:max-h-none print:border-0 print:shadow-none ${larga ? "max-w-3xl" : "max-w-2xl"}`}
      >
        <h2 className="mb-4 text-base font-semibold print:hidden">{titulo}</h2>
        {children}
      </div>
    </div>
  );
}
