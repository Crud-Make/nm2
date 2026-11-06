import { useEquipe } from "../../api/arvore";
import { useTagsDoEspaco } from "../../api/cadastros";
import type { AcaoDeLote, PedidoDeLote } from "../../api/lote";
import { useStatusDoNo } from "../../api/status";
import type { Lista, Prioridade as TipoDePrioridade, Status } from "../../api/tipos";
import { doCampo } from "../../datas";
import { ordenarStatus } from "../../regras";
import { PRIORIDADES, ROTULO_DA_PRIORIDADE } from "../../rotulos";
import { EscolhaMultipla } from "../escolha-multipla";

export type ValorDoLote = Omit<PedidoDeLote, "ids" | "acao">;

interface Props {
  acao: AcaoDeLote;
  valor: ValorDoLote;
  lista: Lista;
  listas: readonly Lista[];
  status: readonly Status[];
  aoMudar: (valor: ValorDoLote) => void;
}

const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";

// cada ação pede o seu valor; duplicar, arquivar e apagar não pedem nada
export function ValorDoLote(p: Props) {
  const mudar = (parte: ValorDoLote) => p.aoMudar({ ...p.valor, ...parte });
  if (p.acao === "status")
    return (
      <EscolhaDeStatus
        status={p.status}
        valor={p.valor.statusId}
        aoMudar={(statusId) => mudar({ statusId })}
      />
    );
  if (p.acao === "responsaveis")
    return (
      <Pessoas
        valor={p.valor.responsavelIds ?? []}
        aoMudar={(responsavelIds) => mudar({ responsavelIds })}
      />
    );
  if (p.acao === "tags")
    return (
      <Tags
        espacoId={p.lista.espacoId}
        valor={p.valor.tagIds ?? []}
        aoMudar={(tagIds) => mudar({ tagIds })}
      />
    );
  if (p.acao === "lista") return <OutraLista {...p} aoMudar={mudar} />;
  if (p.acao === "prazo") return <Prazo aoMudar={(prazo) => mudar({ prazo })} />;
  if (p.acao === "prioridade")
    return (
      <Prioridade valor={p.valor.prioridade} aoMudar={(prioridade) => mudar({ prioridade })} />
    );
  return null;
}

// limpar a data tira o prazo das selecionadas
function Prazo({ aoMudar }: { aoMudar: (prazo: string | null) => void }) {
  return (
    <input
      aria-label="Novo prazo"
      type="date"
      className={CAMPO}
      onChange={(e) => aoMudar(doCampo(e.target.value, false))}
    />
  );
}

function Prioridade(p: {
  valor: TipoDePrioridade | undefined;
  aoMudar: (v: TipoDePrioridade | undefined) => void;
}) {
  return (
    <select
      aria-label="Nova prioridade"
      className={CAMPO}
      value={p.valor ?? ""}
      onChange={(e) => p.aoMudar(PRIORIDADES.find((x) => x === e.target.value))}
    >
      <option value="">Escolha a prioridade</option>
      {PRIORIDADES.map((x) => (
        <option key={x} value={x}>
          {ROTULO_DA_PRIORIDADE[x]}
        </option>
      ))}
    </select>
  );
}

function EscolhaDeStatus(p: {
  status: readonly Status[];
  valor: string | undefined;
  rotulo?: string;
  aoMudar: (id: string) => void;
}) {
  return (
    <select
      aria-label={p.rotulo ?? "Novo status"}
      className={CAMPO}
      value={p.valor ?? ""}
      onChange={(e) => p.aoMudar(e.target.value)}
    >
      <option value="">Escolha o status</option>
      {ordenarStatus(p.status).map((s) => (
        <option key={s.id} value={s.id}>
          {s.nome}
        </option>
      ))}
    </select>
  );
}

function Pessoas({ valor, aoMudar }: { valor: string[]; aoMudar: (ids: string[]) => void }) {
  const equipe = useEquipe();
  return (
    <EscolhaMultipla
      rotulo="Novos responsáveis"
      opcoes={equipe.data ?? []}
      escolhidos={valor}
      vazio="Escolha os responsáveis"
      aoMudar={aoMudar}
    />
  );
}

function Tags(p: { espacoId: string; valor: string[]; aoMudar: (ids: string[]) => void }) {
  const tags = useTagsDoEspaco(p.espacoId);
  return (
    <EscolhaMultipla
      rotulo="Tags a acrescentar"
      opcoes={tags.data ?? []}
      escolhidos={p.valor}
      vazio="Escolha as tags"
      aoMudar={p.aoMudar}
    />
  );
}

// mudar de lista pede o status na lista nova, que pode ter status próprios
function OutraLista(p: Props) {
  const destino = useStatusDoNo("lista", p.valor.listaId);
  return (
    <>
      <select
        aria-label="Lista de destino"
        className={CAMPO}
        value={p.valor.listaId ?? ""}
        onChange={(e) =>
          p.aoMudar({
            listaId: e.target.value === "" ? undefined : e.target.value,
            statusId: undefined,
          })
        }
      >
        <option value="">Escolha a lista</option>
        {p.listas
          .filter((l) => l.id !== p.lista.id)
          .map((l) => (
            <option key={l.id} value={l.id}>
              {l.nome}
            </option>
          ))}
      </select>
      {destino.data !== undefined && (
        <EscolhaDeStatus
          rotulo="Status na lista nova"
          status={destino.data.itens}
          valor={p.valor.statusId}
          aoMudar={(statusId) => p.aoMudar({ statusId })}
        />
      )}
    </>
  );
}
