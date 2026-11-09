import { useState } from "react";

import { doCampo, paraCampo } from "../../datas";
import { ESTILO_DA_ENTRADA, type EditorProps } from "./tipos";
import { comoData } from "./valores";

// a data é do fuso do escritório; "Com hora" troca o dia inteiro por dia e hora
export function EditorData({ campo, valor, aoGravar }: EditorProps) {
  const atual = comoData(valor);
  const [comHora, setComHora] = useState(atual?.comHora ?? false);
  const gravar = (texto: string, hora: boolean) => {
    const data = doCampo(texto, hora);
    aoGravar(data === null ? null : { data, comHora: hora });
  };
  const trocarHora = (hora: boolean) => {
    setComHora(hora);
    if (atual !== undefined) gravar(paraCampo(atual.data, hora), hora);
  };
  const texto = paraCampo(atual?.data, comHora);
  return (
    <div className="flex items-center gap-3">
      <input
        key={comHora ? "com-hora" : "dia"}
        aria-label={campo.nome}
        type={comHora ? "datetime-local" : "date"}
        defaultValue={texto}
        onBlur={(e) => e.target.value !== texto && gravar(e.target.value, comHora)}
        className={`${ESTILO_DA_ENTRADA} tabular-nums`}
      />
      <label className="flex shrink-0 items-center gap-1.5 text-xs text-texto-2">
        <input type="checkbox" checked={comHora} onChange={(e) => trocarHora(e.target.checked)} />
        Com hora
      </label>
    </div>
  );
}
