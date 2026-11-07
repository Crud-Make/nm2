import { cn } from "cn";

import type { TarefaNaLista } from "../../api/tipos";
import type { ColunaVisualizacao } from "../../api/visualizacoes";
import { rotuloDaColuna, textoDaColuna, type Nomes } from "../lista/celula";

export type Tamanho = "pequeno" | "medio" | "grande";

interface Props {
  tarefa: TarefaNaLista;
  tamanho: Tamanho;
  campos: readonly ColunaVisualizacao[];
  nomes: Nomes;
  aoAbrir: () => void;
}

const LINHAS_DO_TITULO: Record<Tamanho, string> = {
  pequeno: "truncate",
  medio: "line-clamp-2",
  grande: "line-clamp-3",
};

export function CartaoDaTarefa({ tarefa, tamanho, campos, nomes, aoAbrir }: Props) {
  return (
    <button
      type="button"
      onClick={aoAbrir}
      aria-label={`Abrir ${tarefa.descricao}`}
      className={cn(
        "flex w-full min-w-0 flex-col gap-1 rounded-lg border bg-card text-left hover:bg-pairar",
        tamanho === "pequeno" ? "p-1.5" : "p-2",
      )}
    >
      <span className={cn("text-xs font-medium", LINHAS_DO_TITULO[tamanho])}>
        {tarefa.descricao}
      </span>
      {tarefa.fatal && (
        <span className="text-[11px] font-medium text-destructive">Prazo fatal</span>
      )}
      <ValoresDoCartao tarefa={tarefa} tamanho={tamanho} campos={campos} nomes={nomes} />
    </button>
  );
}

function ValoresDoCartao({ tarefa, tamanho, campos, nomes }: Omit<Props, "aoAbrir">) {
  // no cartão, campo sem valor não aparece
  const valores = campos.flatMap((c) => {
    const valor = textoDaColuna(c, tarefa, nomes);
    if (valor === "—") return [];
    return [{ chave: chaveDo(c), rotulo: rotuloDaColuna(c, nomes.campos), valor }];
  });
  if (valores.length === 0) return null;
  return (
    <span
      className={cn(
        "flex min-w-0 text-[11px] text-texto-2 tabular-nums",
        tamanho === "grande" ? "flex-col gap-0.5" : "flex-wrap gap-x-2",
        tamanho === "pequeno" && "flex-nowrap truncate",
      )}
    >
      {valores.map((v) => (
        <span key={v.chave} className="min-w-0 truncate">
          {tamanho === "grande" && <span className="text-muted-foreground">{v.rotulo}: </span>}
          {v.valor}
        </span>
      ))}
    </span>
  );
}

function chaveDo(c: ColunaVisualizacao) {
  return c.campoId === undefined ? c.campo : `${c.campo}:${c.campoId}`;
}
