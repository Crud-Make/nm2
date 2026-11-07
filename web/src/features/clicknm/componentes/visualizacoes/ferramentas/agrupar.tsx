import type { Campo } from "../../../api/campos";
import type { ConfigVisualizacao } from "../../../api/visualizacoes";
import { agrupamentoDe, type Agrupamento, type ModoSubtarefas } from "../config";

const CLASSE = "h-8 w-full rounded-md border border-input bg-card px-2 text-[13px]";

export const ROTULO_DO_AGRUPAMENTO: Record<Exclude<Agrupamento["tipo"], "campo">, string> = {
  status: "Status",
  responsavel: "Responsável",
  prioridade: "Prioridade",
  tag: "Tag",
  prazo: "Prazo",
  nenhum: "Sem agrupar",
};

const AGRUPAVEIS: readonly Campo["tipo"][] = ["lista_suspensa", "etiquetas", "pessoas", "caixa"];

function lerAgrupamento(valor: string): Agrupamento {
  if (valor.startsWith("campo:")) return { tipo: "campo", campoId: valor.slice(6) };
  const tipo = Object.keys(ROTULO_DO_AGRUPAMENTO).find((t) => t === valor);
  return tipo === undefined ? { tipo: "status" } : { tipo: tipoFixo(tipo) };
}

function tipoFixo(t: string): Exclude<Agrupamento["tipo"], "campo"> {
  const tipos = ["status", "responsavel", "prioridade", "tag", "prazo", "nenhum"] as const;
  return tipos.find((x) => x === t) ?? "status";
}

interface Props {
  config: ConfigVisualizacao;
  campos: readonly Campo[];
  aoMudar: (c: ConfigVisualizacao) => void;
}

export function Agrupar({ config, campos, aoMudar }: Props) {
  const atual = agrupamentoDe(config);
  const valor = atual.tipo === "campo" ? `campo:${atual.campoId ?? ""}` : atual.tipo;
  return (
    <label className="flex flex-col gap-1 text-texto-2">
      Agrupar por
      <select
        className={CLASSE}
        value={valor}
        onChange={(e) => aoMudar({ ...config, agruparPor: lerAgrupamento(e.target.value) })}
      >
        {Object.entries(ROTULO_DO_AGRUPAMENTO).map(([tipo, nome]) => (
          <option key={tipo} value={tipo}>
            {nome}
          </option>
        ))}
        {campos
          .filter((c) => AGRUPAVEIS.includes(c.tipo))
          .map((c) => (
            <option key={c.id} value={`campo:${c.id}`}>
              {c.nome}
            </option>
          ))}
      </select>
    </label>
  );
}

const MODOS: readonly (readonly [ModoSubtarefas, string])[] = [
  ["recolhidas", "Recolhidas (só a contagem)"],
  ["expandidas", "Expandidas abaixo da tarefa"],
  ["como_linhas", "Como linhas soltas"],
];

export function Subtarefas({ config, aoMudar }: Omit<Props, "campos">) {
  const modo = config.subtarefas ?? "recolhidas";
  return (
    <fieldset className="flex flex-col gap-1">
      <legend className="mb-1 text-texto-2">Subtarefas</legend>
      {MODOS.map(([m, rotulo]) => (
        <label key={m} className="flex items-center gap-2">
          <input
            type="radio"
            name="subtarefas"
            checked={modo === m}
            onChange={() => aoMudar({ ...config, subtarefas: m })}
          />
          {rotulo}
        </label>
      ))}
      <label className="mt-1 flex items-center gap-2 border-t pt-2">
        <input
          type="checkbox"
          checked={config.incluirSubtarefas ?? false}
          onChange={(e) => aoMudar({ ...config, incluirSubtarefas: e.target.checked })}
        />
        Aplicar o filtro também às subtarefas
      </label>
    </fieldset>
  );
}
