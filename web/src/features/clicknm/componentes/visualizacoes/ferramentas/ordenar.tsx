import type { Campo } from "../../../api/campos";
import type { ConfigVisualizacao, OrdenacaoVisualizacao } from "../../../api/visualizacoes";

type CampoFixo = Exclude<OrdenacaoVisualizacao["campo"], "campo">;

const ROTULO: Record<CampoFixo, string> = {
  ordem: "Ordem manual",
  prazo: "Prazo",
  inicio: "Início",
  prioridade: "Prioridade",
  criadaEm: "Criada em",
  atualizadaEm: "Atualizada em",
  nome: "Nome",
};
const FIXOS = Object.keys(ROTULO).filter((c): c is CampoFixo => c in ROTULO);

// os tipos que o back aceita ordenar (o progresso só no manual)
const ORDENAVEIS: readonly Campo["tipo"][] = [
  "texto",
  "email",
  "telefone",
  "url",
  "numero",
  "moeda",
  "data",
  "avaliacao",
  "caixa",
  "progresso",
];
const ordenavel = (c: Campo) =>
  ORDENAVEIS.includes(c.tipo) &&
  (c.tipo !== "progresso" || (c.config.modo ?? "manual") === "manual");

const MAXIMO = 3;
const CLASSE = "h-8 min-w-0 rounded-md border border-input bg-card px-2 text-[13px]";

function lerCampo(valor: string, atual: OrdenacaoVisualizacao): OrdenacaoVisualizacao {
  const { direcao } = atual;
  if (valor.startsWith("campo:")) return { campo: "campo", campoId: valor.slice(6), direcao };
  return { campo: FIXOS.find((c) => c === valor) ?? "ordem", direcao };
}

interface Props {
  config: ConfigVisualizacao;
  campos: readonly Campo[];
  aoMudar: (c: ConfigVisualizacao) => void;
}

export function Ordenar({ config, campos, aoMudar }: Props) {
  const itens = config.ordenarPor ?? [];
  const mudar = (ordenarPor: OrdenacaoVisualizacao[]) => aoMudar({ ...config, ordenarPor });
  return (
    <div className="flex flex-col gap-2">
      {itens.length === 0 && <p className="text-muted-foreground">Na ordem manual.</p>}
      {itens.map((o, i) => (
        <LinhaDaOrdem
          key={i}
          indice={i}
          ordem={o}
          campos={campos.filter(ordenavel)}
          aoMudar={(nova) =>
            mudar(
              nova === undefined
                ? itens.filter((_, j) => j !== i)
                : itens.map((x, j) => (j === i ? nova : x)),
            )
          }
        />
      ))}
      {itens.length < MAXIMO && (
        <button
          type="button"
          className="h-8 self-start rounded-md px-2 text-texto-2 hover:bg-pairar hover:text-foreground"
          onClick={() => mudar([...itens, { campo: "prazo", direcao: "asc" }])}
        >
          + Ordenação
        </button>
      )}
    </div>
  );
}

interface LinhaProps {
  indice: number;
  ordem: OrdenacaoVisualizacao;
  campos: readonly Campo[];
  aoMudar: (o: OrdenacaoVisualizacao | undefined) => void;
}

function LinhaDaOrdem({ indice, ordem, campos, aoMudar }: LinhaProps) {
  const valor = ordem.campo === "campo" ? `campo:${ordem.campoId ?? ""}` : ordem.campo;
  return (
    <div className="grid grid-cols-[1fr_8rem_auto] gap-1">
      <select
        aria-label={`Ordenar por ${indice + 1}`}
        className={CLASSE}
        value={valor}
        onChange={(e) => aoMudar(lerCampo(e.target.value, ordem))}
      >
        {FIXOS.map((c) => (
          <option key={c} value={c}>
            {ROTULO[c]}
          </option>
        ))}
        {campos.map((c) => (
          <option key={c.id} value={`campo:${c.id}`}>
            {c.nome}
          </option>
        ))}
      </select>
      <Direcao indice={indice} ordem={ordem} aoMudar={aoMudar} />
      <button
        type="button"
        aria-label={`Tirar a ordenação ${indice + 1}`}
        className="h-8 rounded-md px-2 text-texto-2 hover:bg-pairar hover:text-foreground"
        onClick={() => aoMudar(undefined)}
      >
        ×
      </button>
    </div>
  );
}

function Direcao({ indice, ordem, aoMudar }: Omit<LinhaProps, "campos">) {
  return (
    <select
      aria-label={`Direção ${indice + 1}`}
      className={CLASSE}
      value={ordem.direcao}
      onChange={(e) => aoMudar({ ...ordem, direcao: e.target.value === "desc" ? "desc" : "asc" })}
    >
      <option value="asc">Crescente</option>
      <option value="desc">Decrescente</option>
    </select>
  );
}
