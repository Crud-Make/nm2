import { cn } from "cn";
import { useState } from "react";

import type { Horario } from "../api/agendar";

interface Props {
  horarios: Horario[];
  aoEscolher: (horario: Horario) => void;
}

// um dia por vez: a lista de horas seguida ficaria enorme no celular
function diasDe(horarios: Horario[]): string[] {
  return [...new Set(horarios.map((h) => h.dia))];
}

export function EscolhaDeHorario({ horarios, aoEscolher }: Props) {
  const dias = diasDe(horarios);
  const [diaEscolhido, setDia] = useState(dias[0]);
  // a lista pode voltar sem o dia escolhido (horário ocupado recarrega)
  const dia = diaEscolhido !== undefined && dias.includes(diaEscolhido) ? diaEscolhido : dias[0];
  const [verTodos, setVerTodos] = useState(false);
  const doDia = horarios.filter((h) => h.dia === dia);
  const preferidos = doDia.filter((h) => h.preferido);
  // começo e fim de expediente só aparecem a pedido ou quando não sobrou outro
  const mostrar = verTodos || preferidos.length === 0 ? doDia : preferidos;

  return (
    <>
      <p className="mb-2 text-base font-medium">Escolha o dia</p>
      <BotoesDeDia
        dias={dias}
        dia={dia}
        aoTrocar={(d) => {
          setDia(d);
          setVerTodos(false);
        }}
      />

      <p className="mb-2 text-base font-medium">Escolha a hora</p>
      <div className="grid grid-cols-3 gap-2">
        {mostrar.map((h) => (
          <button
            key={h.inicio}
            type="button"
            onClick={() => aoEscolher(h)}
            className="min-h-14 rounded-lg border border-input bg-card text-lg font-medium tabular-nums hover:bg-pairar"
          >
            {h.hora}
          </button>
        ))}
      </div>

      {!verTodos && preferidos.length > 0 && doDia.length > preferidos.length && (
        <VerTodos aoClicar={() => setVerTodos(true)} />
      )}
    </>
  );
}

interface DiasProps {
  dias: string[];
  dia: string | undefined;
  aoTrocar: (dia: string) => void;
}

function BotoesDeDia({ dias, dia, aoTrocar }: DiasProps) {
  return (
    <div className="mb-6 flex flex-wrap gap-2">
      {dias.map((d) => (
        <button
          key={d}
          type="button"
          aria-pressed={d === dia}
          onClick={() => aoTrocar(d)}
          className={cn(
            "min-h-12 rounded-lg border px-4 text-base",
            d === dia
              ? "border-primary bg-primary font-medium text-primary-foreground"
              : "border-input bg-card text-foreground hover:bg-pairar",
          )}
        >
          {d}
        </button>
      ))}
    </div>
  );
}

function VerTodos({ aoClicar }: { aoClicar: () => void }) {
  return (
    <button
      type="button"
      onClick={aoClicar}
      className="mt-4 min-h-12 text-base text-canal-acento-texto underline-offset-4 hover:underline"
    >
      Ver todos os horários deste dia
    </button>
  );
}
