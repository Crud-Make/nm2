import type { EdicaoDaTarefa } from "../../api/ficha";
import type { TarefaCompleta } from "../../api/tipos";
import { doCampo, paraCampo } from "../../datas";
import { Linha } from "./linha-do-campo";

interface Props {
  tarefa: TarefaCompleta;
  gravar: (corpo: EdicaoDaTarefa) => void;
}

// início e prazo seguem o mesmo "com hora"; sem hora, o prazo vale o dia todo
export function DatasDaTarefa({ tarefa, gravar }: Props) {
  const comHora = tarefa.prazoComHora ?? true;
  const trocarHora = (novo: boolean) => {
    const corpo: EdicaoDaTarefa = { prazoComHora: novo };
    if (tarefa.prazo !== undefined) corpo.prazo = doCampo(paraCampo(tarefa.prazo, novo), novo);
    if (tarefa.inicio !== undefined) corpo.inicio = doCampo(paraCampo(tarefa.inicio, novo), novo);
    gravar(corpo);
  };
  return (
    <>
      <Linha rotulo="Início">
        <CampoData
          rotulo="Início"
          iso={tarefa.inicio}
          comHora={comHora}
          aoGravar={(inicio) => gravar({ inicio })}
        />
      </Linha>
      <Linha rotulo="Prazo">
        <div className="flex flex-wrap items-center gap-3">
          <CampoData
            rotulo="Prazo"
            iso={tarefa.prazo}
            comHora={comHora}
            aoGravar={(prazo) => gravar({ prazo })}
          />
          <label className="flex items-center gap-1 text-xs text-texto-2">
            <input
              type="checkbox"
              checked={comHora}
              onChange={(e) => trocarHora(e.target.checked)}
            />
            Com hora
          </label>
        </div>
      </Linha>
    </>
  );
}

interface CampoProps {
  rotulo: string;
  iso: string | undefined;
  comHora: boolean;
  aoGravar: (iso: string | null) => void;
}

function CampoData({ rotulo, iso, comHora, aoGravar }: CampoProps) {
  const atual = paraCampo(iso, comHora);
  return (
    <input
      key={`${atual}:${comHora}`}
      aria-label={rotulo}
      type={comHora ? "datetime-local" : "date"}
      defaultValue={atual}
      onBlur={(e) => e.target.value !== atual && aoGravar(doCampo(e.target.value, comHora))}
      className="h-8 rounded-md border border-input bg-card px-2 text-[13px] tabular-nums"
    />
  );
}
