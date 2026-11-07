import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import { useSprintsDaPasta, useTravarPrevisao, type Sprint } from "../../api/sprints";
import { ddmmaaaa, formatarMedida, hojeEmSaoPaulo, textoDosDias } from "../../sprints";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { EscolhaDasAbertas } from "./escolha-das-abertas";

interface Props {
  pastaId: string;
  listaId: string;
  // tarefas abertas da lista: a escolha da sprint fechada só aparece com alguma
  abertas: number;
  podeConfigurar: boolean;
}

const ESTADO = {
  atual: "Atual",
  futura: "Futura",
  fechada: "Fechada",
} as const;

// a faixa no alto da lista de sprint: datas, dias que faltam e previsão contra o concluído
export function FaixaDaSprint(p: Props) {
  const consulta = useSprintsDaPasta(p.pastaId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando a sprint">
        <Esqueleto className="h-10 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível carregar os dados da sprint.{" "}
        <button type="button" className="underline" onClick={() => void consulta.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  const sprint = consulta.data.sprints.find((s) => s.listaId === p.listaId);
  if (sprint === undefined) return null;
  return <Faixa {...p} sprint={sprint} medida={consulta.data.config.medida} />;
}

function Faixa(p: Props & { sprint: Sprint; medida: "estimativa" | "pontos" }) {
  const { sprint, medida } = p;
  const fechada = sprint.estado === "fechada";
  return (
    <section aria-label="Sprint" className="flex flex-col gap-2 border-y py-2 text-sm">
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
        <span className="font-medium">{ESTADO[sprint.estado]}</span>
        <span className="tabular-nums">
          {ddmmaaaa(sprint.inicio)} a {ddmmaaaa(sprint.fim)}
        </span>
        {sprint.estado === "atual" && (
          <span className="text-texto-2">{textoDosDias(sprint.fim, hojeEmSaoPaulo())}</span>
        )}
        <span className="tabular-nums">
          <span className="text-texto-2">
            Previsão {sprint.travada ? "travada" : "(não travada)"}:
          </span>{" "}
          {formatarMedida(sprint.previsao, medida)}
        </span>
        <span className="tabular-nums">
          <span className="text-texto-2">Concluído:</span>{" "}
          {formatarMedida(sprint.concluido, medida)}
        </span>
        {p.podeConfigurar && !fechada && <Travar listaId={p.listaId} travada={sprint.travada} />}
      </div>
      {p.podeConfigurar && fechada && p.abertas > 0 && <EscolhaDasAbertas listaId={p.listaId} />}
    </section>
  );
}

function Travar({ listaId, travada }: { listaId: string; travada: boolean }) {
  const travar = useTravarPrevisao(listaId);
  return (
    <span className="flex items-center gap-2">
      <Button
        variante="contorno"
        className="h-7"
        disabled={travar.isPending}
        onClick={() => travar.mutate()}
      >
        {travada ? "Travar previsão de novo" : "Travar previsão"}
      </Button>
      <ErroPerto texto={mensagemDoErro(travar.error)} />
    </span>
  );
}
