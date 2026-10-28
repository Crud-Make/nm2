import type { ErrorComponentProps } from "@tanstack/react-router";

export function ErroDaRota({ reset }: ErrorComponentProps) {
  return (
    <div role="alert" className="grid min-h-svh place-items-center p-6 text-center">
      <div className="space-y-2">
        <p>Algo deu errado nesta tela.</p>
        <button type="button" className="underline" onClick={reset}>
          Tentar de novo
        </button>
      </div>
    </div>
  );
}
