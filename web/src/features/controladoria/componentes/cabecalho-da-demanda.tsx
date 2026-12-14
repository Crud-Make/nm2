import { cn } from "cn";

import { useRotuloDaArea } from "../api/clientes";
import { mensagemDeGravacao, useEditarPasta, type Pasta, type Urgencia } from "../api/pasta";
import { estiloDaArea, estiloDoStatus } from "../estilos";
import { CampoQueGrava } from "./campo-que-grava";
import { Icone } from "./icones";
import { TrocaDeStatus } from "./troca-de-status";

// 4 níveis, iguais ao NM ONE (useClientes.ts:83-91)
const URGENCIAS: Record<Urgencia, { rotulo: string; texto: string }> = {
  sem_pressa: { rotulo: "Sem pressa", texto: "text-muted-foreground" },
  normal: { rotulo: "Normal", texto: "text-foreground" },
  alta: { rotulo: "Alta", texto: "text-atencao" },
  urgente: { rotulo: "Urgente", texto: "text-destructive" },
};
const LISTA_DE_URGENCIAS = Object.keys(URGENCIAS) as Urgencia[];

const iniciais = (nome: string) =>
  nome
    .trim()
    .split(/\s+/)
    .filter(Boolean)
    .map((p) => p[0]?.toUpperCase() ?? "")
    .filter((_, i, todas) => i === 0 || i === todas.length - 1)
    .join("");

// o topo da demanda (DemandaDoCliente.tsx:60-120): avatar, nome do cliente editável, status, urgência e prazo
export function CabecalhoDaDemanda({ pasta }: { pasta: Pasta }) {
  const area = estiloDaArea(pasta.area);
  const rotuloDaArea = useRotuloDaArea();
  return (
    <header className="flex items-start gap-3">
      <span
        aria-hidden="true"
        className="grid size-11 shrink-0 place-items-center rounded-full bg-muted text-sm font-semibold"
      >
        {iniciais(pasta.nome)}
      </span>
      <div className="min-w-0 flex-1 space-y-1">
        <CampoQueGrava pasta={pasta} campo="nome" rotulo="Nome do cliente" titulo />
        <p className="flex flex-wrap items-center gap-1.5 px-1 text-xs text-muted-foreground">
          <Icone nome={area.icone} classe={cn("size-3", area.texto)} />
          {rotuloDaArea(pasta.area)}
        </p>
        <div className="flex flex-wrap items-end gap-3 px-1 pt-1">
          <div className="space-y-1 text-xs text-muted-foreground">
            <span className="block">Status</span>
            <span className="flex h-9 items-center gap-2 rounded-full border px-1 pr-3 text-sm text-foreground">
              <TrocaDeStatus id={pasta.id} nome={pasta.nome} status={pasta.status} />
              {estiloDoStatus(pasta.status).rotulo}
            </span>
          </div>
          <SeletorDeUrgencia pasta={pasta} />
          <CampoQueGrava
            pasta={pasta}
            campo="prazoEstimado"
            rotulo="Prazo estimado"
            tipo="date"
            classe="w-44"
          />
        </div>
      </div>
    </header>
  );
}

function SeletorDeUrgencia({ pasta }: { pasta: Pasta }) {
  const editar = useEditarPasta();
  return (
    <label className="space-y-1 text-xs text-muted-foreground">
      <span className="block">Urgência</span>
      <select
        value={pasta.urgencia}
        disabled={editar.isPending}
        onChange={(e) => {
          const urgencia = LISTA_DE_URGENCIAS.find((u) => u === e.target.value);
          if (urgencia !== undefined) {
            editar.mutate({ id: pasta.id, campos: { urgencia } });
          }
        }}
        className={cn(
          "block h-9 rounded-lg border border-input bg-card px-2 text-sm",
          URGENCIAS[pasta.urgencia].texto,
        )}
      >
        {LISTA_DE_URGENCIAS.map((u) => (
          <option key={u} value={u}>
            {URGENCIAS[u].rotulo}
          </option>
        ))}
      </select>
      {editar.isError && (
        <span role="alert" className="block text-destructive">
          {mensagemDeGravacao(editar.error)}
        </span>
      )}
    </label>
  );
}
