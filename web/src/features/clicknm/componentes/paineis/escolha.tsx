const CLASSE = "h-8 min-w-0 rounded-md border border-input bg-card px-2 text-[13px]";

interface Props<T extends string> {
  rotulo: string;
  valor: T;
  opcoes: readonly (readonly [T, string])[];
  aoMudar: (v: T) => void;
}

export function Escolha<T extends string>({ rotulo, valor, opcoes, aoMudar }: Props<T>) {
  return (
    <label className="flex flex-col gap-1">
      <span className="text-xs text-texto-2">{rotulo}</span>
      <select
        className={CLASSE}
        value={valor}
        onChange={(e) => {
          const achada = opcoes.find(([v]) => v === e.target.value);
          if (achada) aoMudar(achada[0]);
        }}
      >
        {opcoes.map(([v, r]) => (
          <option key={v} value={v}>
            {r}
          </option>
        ))}
      </select>
    </label>
  );
}

interface NumeroProps {
  rotulo: string;
  valor: number;
  minimo: number;
  maximo: number;
  aoMudar: (v: number) => void;
}

// fora da faixa, fica no limite: o contrato recusa o resto
export function Numero({ rotulo, valor, minimo, maximo, aoMudar }: NumeroProps) {
  return (
    <label className="flex flex-col gap-1">
      <span className="text-xs text-texto-2">{rotulo}</span>
      <input
        type="number"
        min={minimo}
        max={maximo}
        value={valor}
        onChange={(e) =>
          aoMudar(Math.min(maximo, Math.max(minimo, Math.round(Number(e.target.value) || minimo))))
        }
        className={`${CLASSE} w-24 tabular-nums`}
      />
    </label>
  );
}

export const CLASSE_DO_CAMPO = CLASSE;
