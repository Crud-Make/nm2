import type { ReactNode } from "react";

export const CAMPO =
  "h-10 w-full rounded-lg border border-input bg-card px-3 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none aria-invalid:border-destructive";

interface PropsDaEscolha<T extends string> {
  id: string;
  valor: T | "";
  opcoes: readonly (readonly [T, string])[];
  aoMudar: (valor: T) => void;
  vazio?: string;
  rotulo?: string;
}

// select nativo com o valor tipado, sem cast
export function Escolha<T extends string>(p: PropsDaEscolha<T>) {
  return (
    <select
      id={p.id}
      aria-label={p.rotulo}
      className={CAMPO}
      value={p.valor}
      onChange={(e) => {
        const achada = p.opcoes.find(([v]) => v === e.target.value);
        if (achada !== undefined) p.aoMudar(achada[0]);
      }}
    >
      {p.vazio !== undefined && (
        <option value="" disabled>
          {p.vazio}
        </option>
      )}
      {p.opcoes.map(([v, r]) => (
        <option key={v} value={v}>
          {r}
        </option>
      ))}
    </select>
  );
}

export function ErroDoCampo({ id, children }: { id: string; children?: ReactNode }) {
  if (children === undefined) return null;
  return (
    <p id={id} role="alert" className="text-sm text-destructive">
      {children}
    </p>
  );
}
