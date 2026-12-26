import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useTarefas } from "../api/tarefas";
import { CartaoDaTarefa } from "./cartao";
import { consultaDe, temFiltro, type FiltrosDaTela } from "./filtros";

const POR_PAGINA = 50;

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando tarefas">
      <div className="space-y-1">
        {[0, 1, 2, 3, 4, 5].map((i) => (
          <Esqueleto key={i} className="h-9 w-full" />
        ))}
      </div>
    </Carregando>
  );
}

function Vazio({ comFiltro }: { comFiltro: boolean }) {
  if (comFiltro) {
    return (
      <div className="rounded-lg border">
        <EstadoVazio titulo="Nenhuma tarefa encontrada para este filtro." />
      </div>
    );
  }
  return (
    <div className="rounded-lg border">
      <EstadoVazio titulo="Nenhuma tarefa">Use Nova tarefa para criar a primeira.</EstadoVazio>
    </div>
  );
}

function Paginacao(p: { pagina: number; total: number; aoMudar: (pagina: number) => void }) {
  const paginas = Math.ceil(p.total / POR_PAGINA);
  if (paginas <= 1) return null;
  return (
    <div className="flex items-center justify-between gap-2 text-sm">
      <p className="tabular-nums">
        Página {p.pagina} de {paginas}
      </p>
      <div className="flex gap-2">
        <Button
          variante="contorno"
          className="h-8"
          disabled={p.pagina <= 1}
          onClick={() => p.aoMudar(p.pagina - 1)}
        >
          Anterior
        </Button>
        <Button
          variante="contorno"
          className="h-8"
          disabled={p.pagina >= paginas}
          onClick={() => p.aoMudar(p.pagina + 1)}
        >
          Próxima
        </Button>
      </div>
    </div>
  );
}

export function ListaDeTarefas(p: {
  filtros: FiltrosDaTela;
  aberto?: string;
  aoPagina: (pagina: number) => void;
}) {
  const consulta = useTarefas(consultaDe(p.filtros));
  if (consulta.isPending) return <Esqueletos />;
  if (consulta.data === undefined) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as tarefas. Confira a conexão e tente de novo."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const { itens, total } = consulta.data;
  if (itens.length === 0) return <Vazio comFiltro={temFiltro(p.filtros)} />;
  return (
    <div className="space-y-2">
      <p className="text-xs text-muted-foreground tabular-nums">
        {total} {total === 1 ? "tarefa" : "tarefas"}
      </p>
      <div className="divide-y overflow-hidden rounded-lg border bg-card">
        {itens.map((tarefa) => (
          <CartaoDaTarefa key={tarefa.id} tarefa={tarefa} aberto={p.aberto} />
        ))}
      </div>
      <Paginacao pagina={p.filtros.pagina} total={total} aoMudar={p.aoPagina} />
    </div>
  );
}
