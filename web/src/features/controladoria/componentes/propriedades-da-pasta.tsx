import { cn } from "cn";
import { useEffect, useRef, useState } from "react";

import { Esqueleto } from "@/ui/estado";

import { useProcessosDaPasta } from "../api/abas-ligadas";
import { useAreas, useEquipe, useRotuloDaArea } from "../api/clientes";
import {
  mensagemDeGravacao,
  useEditarPasta,
  type EdicaoDaPasta,
  type Pasta,
} from "../api/pasta";
import {
  CORES,
  estiloDaPasta,
  iniciais,
  LISTA_DE_CORES,
  LISTA_DE_URGENCIAS,
  URGENCIAS,
} from "../estilos";
import { dataCurta } from "./formatos";
import { Propriedade, TextoNoLugar, Vazio, VALOR } from "./propriedade";
import { StatusDaPasta } from "./status-da-pasta";

const SELETOR = cn(
  VALOR,
  "h-8 max-w-full min-w-0 cursor-pointer appearance-none truncate border-0 bg-transparent",
);

// propriedades em duas colunas, como a tarefa da referência (spec 074, cenário 3)
export function PropriedadesDaPasta({
  pasta,
  aoAbrirProcesso,
}: {
  pasta: Pasta;
  aoAbrirProcesso: (id: string) => void;
}) {
  return (
    // duas colunas só quando o espaço da pasta comporta o valor na linha do rótulo
    <section aria-label="Propriedades" className="@container">
      <div className="grid gap-x-5 gap-y-0.5 @xl:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)]">
      <div className="space-y-0.5">
        <Propriedade icone="ampulheta" rotulo="Status">
          <StatusDaPasta pasta={pasta} />
        </Propriedade>
        <Propriedade icone="agendaRelogio" rotulo="Datas">
          <span className="pl-1.5 whitespace-nowrap tabular-nums">
            {dataCurta(pasta.criadoEm)}
          </span>
          <span aria-hidden="true" className="text-muted-foreground">
            →
          </span>
          <TextoNoLugar
            pasta={pasta}
            campo="prazoEstimado"
            rotulo="Prazo estimado"
            tipo="date"
            mostrar={dataCurta}
          />
        </Propriedade>
        <Propriedade icone="balanca" rotulo="Área">
          <AreaNoLugar pasta={pasta} />
        </Propriedade>
        <Propriedade icone="lista" rotulo="Etiquetas">
          <TextoNoLugar
            pasta={pasta}
            campo="palavrasChave"
            rotulo="Etiquetas"
          />
        </Propriedade>
      </div>
      <div className="space-y-0.5">
        <Propriedade icone="pessoas" rotulo="Responsáveis">
          <Responsavel pasta={pasta} campo="advogadoId" rotulo="Advogado" />
          <Responsavel pasta={pasta} campo="estagiarioId" rotulo="Estagiário" />
          <NomesDosResponsaveis pasta={pasta} />
        </Propriedade>
        <Propriedade icone="alarme" rotulo="Prioridade">
          <Prioridade pasta={pasta} />
        </Propriedade>
        <Propriedade icone="martelo" rotulo="Processo">
          <PrimeiroProcesso pasta={pasta} aoAbrir={aoAbrirProcesso} />
        </Propriedade>
        <Propriedade icone="pasta" rotulo="Cor">
          <PaletaDeCores pasta={pasta} />
        </Propriedade>
      </div>
      </div>
    </section>
  );
}

function useGravar(pasta: Pasta) {
  const editar = useEditarPasta();
  const gravar = (campos: EdicaoDaPasta) =>
    editar.mutate({ id: pasta.id, campos });
  const erro = editar.isError ? (
    <span role="alert" className="w-full text-xs text-destructive">
      {mensagemDeGravacao(editar.error)}
    </span>
  ) : null;
  return { gravar, erro, pendente: editar.isPending };
}

function AreaNoLugar({ pasta }: { pasta: Pasta }) {
  const areas = useAreas();
  const rotulo = useRotuloDaArea();
  const { gravar, erro, pendente } = useGravar(pasta);
  const opcoes = (areas.data ?? []).map((o) => ({
    valor: o.chave,
    rotulo: o.rotulo,
  }));
  if (!opcoes.some((o) => o.valor === pasta.area)) {
    opcoes.unshift({ valor: pasta.area, rotulo: rotulo(pasta.area) });
  }
  return (
    <>
      <select
        aria-label="Área"
        value={pasta.area}
        disabled={pendente}
        onChange={(e) =>
          e.target.value !== pasta.area && gravar({ area: e.target.value })
        }
        className={SELETOR}
      >
        {opcoes.map((o) => (
          <option key={o.valor} value={o.valor}>
            {o.rotulo}
          </option>
        ))}
      </select>
      {erro}
    </>
  );
}

function Responsavel({
  pasta,
  campo,
  rotulo,
}: {
  pasta: Pasta;
  campo: "advogadoId" | "estagiarioId";
  rotulo: string;
}) {
  const equipe = useEquipe();
  const { gravar, erro, pendente } = useGravar(pasta);
  const atual = campo === "advogadoId" ? pasta.advogado : pasta.estagiario;
  const cor = estiloDaPasta(pasta);
  const nome = atual === undefined ? `${rotulo}: vazio` : `${rotulo}: ${atual.nome}`;
  // o avatar na linha, como na referência; o seletor nativo fica por cima dele, invisível
  return (
    <span className="relative flex items-center" title={nome}>
      <span
        aria-hidden="true"
        className={cn(
          "grid size-6 shrink-0 place-items-center rounded-full text-[10px] font-semibold ring-2 ring-background",
          atual === undefined
            ? "border border-dashed border-muted-foreground/60 bg-transparent text-muted-foreground"
            : cn(cor.fundo, "text-white"),
        )}
      >
        {atual === undefined ? "?" : iniciais(atual.nome)}
      </span>
      <select
        aria-label={rotulo}
        value={atual?.id ?? ""}
        disabled={pendente || equipe.isPending}
        onChange={(e) => {
          const id = e.target.value === "" ? null : e.target.value;
          gravar(
            campo === "advogadoId" ? { advogadoId: id } : { estagiarioId: id },
          );
        }}
        className="absolute inset-0 cursor-pointer appearance-none rounded-full opacity-0"
      >
        <option value="">{`${rotulo}: vazio`}</option>
        {(equipe.data ?? []).map((u) => (
          <option key={u.id} value={u.id}>
            {u.nome}
          </option>
        ))}
      </select>
      {erro}
    </span>
  );
}

function NomesDosResponsaveis({ pasta }: { pasta: Pasta }) {
  const nomes = [pasta.advogado?.nome, pasta.estagiario?.nome].filter(
    (n) => n !== undefined,
  );
  if (nomes.length === 0) return <Vazio />;
  return (
    <span className="ml-1 min-w-0 truncate" title={nomes.join(", ")}>
      {nomes.join(", ")}
    </span>
  );
}

function Prioridade({ pasta }: { pasta: Pasta }) {
  const { gravar, erro, pendente } = useGravar(pasta);
  return (
    <>
      <select
        aria-label="Prioridade"
        value={pasta.urgencia}
        disabled={pendente}
        onChange={(e) => {
          const urgencia = LISTA_DE_URGENCIAS.find((u) => u === e.target.value);
          if (urgencia !== undefined) gravar({ urgencia });
        }}
        className={cn(SELETOR, URGENCIAS[pasta.urgencia].texto)}
      >
        {LISTA_DE_URGENCIAS.map((u) => (
          <option key={u} value={u}>
            {URGENCIAS[u].rotulo}
          </option>
        ))}
      </select>
      {erro}
    </>
  );
}

// nº e sistema do 1º processo, que abre o processo (DemandaDoCliente.tsx:100-138 do NM ONE)
function PrimeiroProcesso({
  pasta,
  aoAbrir,
}: {
  pasta: Pasta;
  aoAbrir: (id: string) => void;
}) {
  const processos = useProcessosDaPasta(pasta.id);
  if (processos.isPending) return <Esqueleto className="h-4 w-40" />;
  if (processos.isError) {
    return (
      <span className="text-xs text-destructive">
        Não foi possível ler os processos
      </span>
    );
  }
  const primeiro = processos.data[0];
  if (primeiro === undefined) return <Vazio />;
  return (
    <button
      type="button"
      className={cn(VALOR, "tabular-nums underline-offset-2 hover:underline")}
      onClick={() => aoAbrir(primeiro.id)}
    >
      {primeiro.numeroCnj}
      {primeiro.tribunal !== undefined && (
        <span className="text-muted-foreground"> · {primeiro.tribunal}</span>
      )}
    </button>
  );
}

// a cor atual numa bolinha; o clique abre as 8 cores (spec 074, cenário 3)
function PaletaDeCores({ pasta }: { pasta: Pasta }) {
  const { gravar, erro, pendente } = useGravar(pasta);
  const [aberta, setAberta] = useState(false);
  const caixa = useRef<HTMLSpanElement>(null);
  useEffect(() => {
    if (!aberta) return;
    const fora = (e: MouseEvent) => {
      if (e.target instanceof Node && !caixa.current?.contains(e.target)) {
        setAberta(false);
      }
    };
    document.addEventListener("mousedown", fora);
    return () => document.removeEventListener("mousedown", fora);
  }, [aberta]);
  const atual = pasta.cor === undefined ? undefined : CORES[pasta.cor];
  return (
    <span
      ref={caixa}
      className="relative flex items-center"
      onKeyDown={(e) => e.key === "Escape" && setAberta(false)}
    >
      <button
        type="button"
        aria-expanded={aberta}
        aria-label={`Cor: ${atual?.rotulo ?? "cor da área"}. Trocar`}
        onClick={() => setAberta((a) => !a)}
        className={cn(VALOR, "flex items-center gap-2")}
      >
        {atual === undefined ? (
          <Vazio />
        ) : (
          <>
            <span
              aria-hidden="true"
              className={cn("size-4 rounded-full", atual.fundo)}
            />
            {atual.rotulo}
          </>
        )}
      </button>
      {aberta && (
        <span
          role="radiogroup"
          aria-label="Cor do cliente"
          className="absolute top-full left-0 z-20 mt-1 grid grid-cols-4 gap-2 rounded-lg border bg-card p-2 shadow-flutuante"
        >
          {LISTA_DE_CORES.map((c) => (
            <button
              key={c}
              type="button"
              role="radio"
              aria-checked={pasta.cor === c}
              aria-label={CORES[c].rotulo}
              title={CORES[c].rotulo}
              disabled={pendente}
              onClick={() => {
                gravar({ cor: pasta.cor === c ? null : c });
                setAberta(false);
              }}
              className={cn(
                "size-6 rounded-full outline-none focus-visible:ring-2 focus-visible:ring-primary",
                CORES[c].fundo,
                pasta.cor === c &&
                  "ring-2 ring-foreground ring-offset-2 ring-offset-card",
              )}
            />
          ))}
        </span>
      )}
      {erro}
    </span>
  );
}
