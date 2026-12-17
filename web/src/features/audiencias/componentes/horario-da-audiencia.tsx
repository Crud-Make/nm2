import { useState } from "react";

import { Input } from "@/ui/input";

import { Campo, type ErroDe } from "./campos-da-nova-audiencia";

// "10:30" + 1 h = "11:30"; perto da meia-noite, para em 23:59
export function maisUmaHora(hora: string): string {
  const [h = 0, m = 0] = hora.split(":").map(Number);
  const total = Math.min(h * 60 + m + 60, 23 * 60 + 59);
  return `${String(Math.floor(total / 60)).padStart(2, "0")}:${String(total % 60).padStart(2, "0")}`;
}

// spec 081, item 1: o término acompanha o início (+1 h) até a pessoa mexer nele
export function useInicioETermino(inicial = "", terminoInicial?: string) {
  const [inicio, setInicio] = useState(inicial);
  const [termino, setTermino] = useState(
    terminoInicial ?? (inicial === "" ? "" : maisUmaHora(inicial)),
  );
  const [mexeu, setMexeu] = useState(false);
  return {
    inicio,
    termino,
    mudarInicio: (h: string) => {
      setInicio(h);
      if (!mexeu && h !== "") setTermino(maisUmaHora(h));
    },
    mudarTermino: (h: string) => {
      setMexeu(true);
      setTermino(h);
    },
  };
}

export function HorarioDaAudiencia({ erroDe, dataHora }: { erroDe: ErroDe; dataHora?: string }) {
  const [data = "", hora = ""] = dataHora?.split("T") ?? [];
  const h = useInicioETermino(hora);
  return (
    <div className="grid grid-cols-[1.4fr_1fr_1fr] gap-3">
      <Campo id="data" rotulo="Data *" erro={erroDe("data")}>
        <Input
          id="data"
          name="data"
          type="date"
          defaultValue={data}
          aria-invalid={erroDe("data") !== undefined}
        />
      </Campo>
      <Campo id="hora" rotulo="Início *">
        <Input
          id="hora"
          name="hora"
          type="time"
          value={h.inicio}
          onChange={(e) => h.mudarInicio(e.target.value)}
          aria-invalid={erroDe("data") !== undefined}
        />
      </Campo>
      <Campo id="horaFim" rotulo="Término previsto" erro={erroDe("fim")}>
        <Input
          id="horaFim"
          name="horaFim"
          type="time"
          value={h.termino}
          onChange={(e) => h.mudarTermino(e.target.value)}
          aria-invalid={erroDe("fim") !== undefined}
        />
      </Campo>
    </div>
  );
}
