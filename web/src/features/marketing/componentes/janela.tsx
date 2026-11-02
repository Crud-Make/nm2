import { useEffect, type ReactNode } from "react";

// janela sobre a tela, como o diálogo do NM ONE; Esc e o fundo fecham
export function Janela({ aoFechar, children }: { aoFechar: () => void; children: ReactNode }) {
  useEffect(() => {
    const tecla = (e: KeyboardEvent) => {
      if (e.key === "Escape") aoFechar();
    };
    window.addEventListener("keydown", tecla);
    return () => window.removeEventListener("keydown", tecla);
  }, [aoFechar]);
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <button
        type="button"
        aria-label="Fechar"
        className="absolute inset-0 bg-foreground/40"
        onClick={aoFechar}
      />
      {children}
    </div>
  );
}
