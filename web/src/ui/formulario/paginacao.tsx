import { Button } from "../button";
import { estiloDaCor } from "./cor";

interface ProgressoProps {
  atual: number;
  total: number;
  cor: string | undefined;
}

// "Página 2 de 3" e a barra; com uma página só, nada
export function Progresso({ atual, total, cor }: ProgressoProps) {
  if (total < 2) return null;
  const rotulo = `Página ${atual + 1} de ${total}`;
  return (
    <div className="flex flex-col gap-1">
      <p className="text-[13px] text-muted-foreground tabular-nums">{rotulo}</p>
      <div
        role="progressbar"
        aria-label={rotulo}
        aria-valuemin={1}
        aria-valuemax={total}
        aria-valuenow={atual + 1}
        className="h-1.5 w-full overflow-hidden rounded-full bg-muted"
      >
        <div
          className="h-full bg-canal-acento"
          style={{ width: `${((atual + 1) / total) * 100}%`, backgroundColor: cor }}
        />
      </div>
    </div>
  );
}

interface BotoesProps {
  primeira: boolean;
  ultima: boolean;
  textoBotao: string;
  enviando: boolean;
  cor: string | undefined;
  aoVoltar: () => void;
}

// o submit continua na página seguinte ou envia, na última
export function Botoes(p: BotoesProps) {
  const texto = p.ultima ? p.textoBotao : "Continuar";
  return (
    <div className="flex gap-2">
      {!p.primeira && (
        <Button variante="contorno" className="h-12 text-base" onClick={p.aoVoltar}>
          Voltar
        </Button>
      )}
      <Button
        type="submit"
        className="h-12 flex-1 text-base"
        style={estiloDaCor(p.cor)}
        disabled={p.enviando}
      >
        {p.enviando ? "Enviando…" : texto}
      </Button>
    </div>
  );
}
