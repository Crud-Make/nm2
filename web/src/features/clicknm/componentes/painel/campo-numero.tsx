import { useState } from "react";

interface Props {
  rotulo: string;
  valor: number | undefined;
  min: number;
  max: number;
  aoGravar: (valor: number | null) => void;
}

// grava ao sair do campo; vazio tira o valor, fora da faixa volta ao que era
export function CampoNumero({ rotulo, valor, min, max, aoGravar }: Props) {
  const [texto, setTexto] = useState(valor === undefined ? "" : String(valor));
  const gravar = () => {
    if (texto.trim() === "") return valor !== undefined && aoGravar(null);
    const n = Number(texto);
    if (!Number.isInteger(n) || n < min || n > max) return setTexto(String(valor ?? ""));
    if (n !== valor) aoGravar(n);
  };
  return (
    <input
      aria-label={rotulo}
      inputMode="numeric"
      value={texto}
      placeholder="—"
      onChange={(e) => setTexto(e.target.value)}
      onBlur={gravar}
      className="h-8 w-28 rounded-md border border-input bg-card px-2 text-[13px] tabular-nums"
    />
  );
}
