import { cn } from "cn";

import { mensagemDeGravacao, useEditarPasta, type Pasta } from "../api/pasta";
import { estiloDoStatus, STATUS, type Status } from "../estilos";
import { Icone } from "./icones";
import { TrocaDeStatus } from "./troca-de-status";

// a ordem do trabalho; "acompanhar" fica fora da seta (spec 074, cenário 3)
const SEQUENCIA: Status[] = [
  "falta_documento",
  "em_andamento",
  "pronto_para_protocolo",
  "feito_protocolo",
  "concluido",
];

export function proximoStatus(status: string): Status | undefined {
  const i = SEQUENCIA.findIndex((s) => s === status);
  return i < 0 ? undefined : SEQUENCIA[i + 1];
}

const BOTAO =
  "grid size-6 shrink-0 place-items-center rounded-md border text-muted-foreground hover:bg-pairar hover:text-foreground disabled:opacity-50";

// pílula colorida (o clique abre os 6 status), seta para o próximo e ✓ para concluir
export function StatusDaPasta({ pasta }: { pasta: Pasta }) {
  const editar = useEditarPasta();
  const estilo = estiloDoStatus(pasta.status);
  const proximo = proximoStatus(pasta.status);
  const trocar = (status: Status) =>
    editar.mutate({ id: pasta.id, campos: { status } });
  return (
    <span className="flex min-w-0 flex-wrap items-center gap-1">
      <span
        className={cn(
          "flex h-7 shrink-0 items-center gap-1 rounded-full pr-2.5 text-xs font-medium whitespace-nowrap",
          estilo.disco,
        )}
      >
        <TrocaDeStatus id={pasta.id} nome={pasta.nome} status={pasta.status} />
        {estilo.rotulo}
      </span>
      {proximo !== undefined && proximo !== "concluido" && (
        <button
          type="button"
          aria-label={`Passar para ${STATUS[proximo].rotulo}`}
          title={`Passar para ${STATUS[proximo].rotulo}`}
          disabled={editar.isPending}
          onClick={() => trocar(proximo)}
          className={BOTAO}
        >
          <Icone nome="proxima" classe="size-3.5" />
        </button>
      )}
      {pasta.status !== "concluido" && (
        <button
          type="button"
          aria-label="Concluir"
          title="Concluir"
          disabled={editar.isPending}
          onClick={() => trocar("concluido")}
          className={BOTAO}
        >
          <Icone nome="ok" classe="size-3.5" />
        </button>
      )}
      {editar.isError && (
        <span role="alert" className="w-full text-xs text-destructive">
          {mensagemDeGravacao(editar.error)}
        </span>
      )}
    </span>
  );
}
