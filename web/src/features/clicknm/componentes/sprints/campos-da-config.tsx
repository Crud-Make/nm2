import { Input } from "@/ui/input";

import type { AoFechar, ConfigSprints, Medida } from "../../api/sprints";
import { DIAS_DA_SEMANA, nomeDoModelo } from "../../sprints";
import { somarDias } from "../../tempo";

export type ValoresDaConfig = Pick<
  ConfigSprints,
  | "duracaoSemanas"
  | "diaInicio"
  | "modeloNome"
  | "medida"
  | "pularNaoUteis"
  | "aoFechar"
  | "painelPorSprint"
>;

// a config padrão do ativar, como o contrato descreve
export const PADRAO: ValoresDaConfig = {
  duracaoSemanas: 1,
  diaInicio: 1,
  modeloNome: "Sprint {N} ({INICIO} – {FIM})",
  medida: "estimativa",
  pularNaoUteis: false,
  aoFechar: "perguntar",
  painelPorSprint: false,
};

const AO_FECHAR: Record<AoFechar, string> = {
  perguntar: "Perguntar aos gestores",
  mover: "Mover as abertas para a próxima",
  manter: "Deixar as abertas onde estão",
};

const MEDIDA: Record<Medida, string> = { estimativa: "Estimativa (horas)", pontos: "Pontos" };

const DURACOES = [1, 2, 3, 4].map(
  (n) => [String(n), n === 1 ? "1 semana" : `${n} semanas`] as const,
);

const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";

interface Props {
  valores: ValoresDaConfig;
  // a sprint da prévia do nome: número e início
  previa: { numero: number; inicio: string };
  aoMudar: (v: ValoresDaConfig) => void;
}

export function CamposDaConfig({ valores: v, previa, aoMudar }: Props) {
  const mudar = (parte: Partial<ValoresDaConfig>) => aoMudar({ ...v, ...parte });
  return (
    <div className="grid max-w-lg grid-cols-[10rem_1fr] items-center gap-x-3 gap-y-2 text-sm">
      <Selecao
        id="sprint-duracao"
        rotulo="Duração"
        valor={String(v.duracaoSemanas)}
        opcoes={DURACOES}
        aoMudar={(x) => mudar({ duracaoSemanas: Number(x) })}
      />
      <Selecao
        id="sprint-dia"
        rotulo="Dia de início"
        valor={String(v.diaInicio)}
        opcoes={DIAS_DA_SEMANA.map((nome, i) => [String(i), nome])}
        aoMudar={(x) => mudar({ diaInicio: Number(x) })}
      />
      <Modelo valores={v} previa={previa} aoMudar={aoMudar} />
      <Selecao
        id="sprint-medida"
        rotulo="Medida"
        valor={v.medida}
        opcoes={Object.entries(MEDIDA)}
        aoMudar={(x) => mudar({ medida: x === "pontos" ? "pontos" : "estimativa" })}
      />
      <Selecao
        id="sprint-ao-fechar"
        rotulo="Ao fechar"
        valor={v.aoFechar}
        opcoes={Object.entries(AO_FECHAR)}
        aoMudar={(x) => mudar({ aoFechar: aoFecharDe(x) })}
      />
      <Marcas valores={v} previa={previa} aoMudar={aoMudar} />
    </div>
  );
}

function Marcas({ valores: v, aoMudar }: Props) {
  const mudar = (parte: Partial<ValoresDaConfig>) => aoMudar({ ...v, ...parte });
  return (
    <>
      <Marcar
        rotulo="Pular dias não úteis (o fim cai no último dia útil)"
        valor={v.pularNaoUteis}
        aoMudar={(pularNaoUteis) => mudar({ pularNaoUteis })}
      />
      <Marcar
        rotulo="Criar um painel em cada sprint"
        valor={v.painelPorSprint}
        aoMudar={(painelPorSprint) => mudar({ painelPorSprint })}
      />
    </>
  );
}

function Modelo({ valores: v, previa, aoMudar }: Props) {
  const fim = somarDias(previa.inicio, v.duracaoSemanas * 7 - 1);
  return (
    <>
      <label htmlFor="sprint-modelo">Modelo do nome</label>
      <div className="flex flex-col gap-1">
        <Input
          id="sprint-modelo"
          className="h-8"
          maxLength={80}
          aria-describedby="sprint-previa"
          value={v.modeloNome}
          onChange={(e) => aoMudar({ ...v, modeloNome: e.target.value })}
        />
        <p id="sprint-previa" className="text-xs text-texto-2">
          Prévia: {nomeDoModelo(v.modeloNome, previa.numero, previa.inicio, fim)}. Use {"{N}"},{" "}
          {"{INICIO}"} e {"{FIM}"}.
        </p>
      </div>
    </>
  );
}

function Selecao(p: {
  id: string;
  rotulo: string;
  valor: string;
  opcoes: readonly (readonly [string, string])[];
  aoMudar: (v: string) => void;
}) {
  return (
    <>
      <label htmlFor={p.id}>{p.rotulo}</label>
      <select
        id={p.id}
        className={CAMPO}
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
      >
        {p.opcoes.map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
    </>
  );
}

function Marcar(p: { rotulo: string; valor: boolean; aoMudar: (v: boolean) => void }) {
  return (
    <>
      <span />
      <label className="flex items-center gap-1.5">
        <input type="checkbox" checked={p.valor} onChange={(e) => p.aoMudar(e.target.checked)} />
        {p.rotulo}
      </label>
    </>
  );
}

function aoFecharDe(valor: string): AoFechar {
  return valor === "mover" || valor === "manter" ? valor : "perguntar";
}
