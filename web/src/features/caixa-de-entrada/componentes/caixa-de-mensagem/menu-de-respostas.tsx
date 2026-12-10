import { cn } from "cn";

import type { RespostaRapida } from "../../api/respostas-rapidas";
import type { MenuDeRespostas } from "./use-menu-de-respostas";

const CAIXA =
  "absolute right-0 bottom-full left-0 z-20 mb-2 max-h-72 overflow-y-auto rounded-xl border bg-card p-1 shadow-flutuante";
const AVISO = cn(CAIXA, "px-3 py-2 text-sm text-muted-foreground");

type AoEscolher = (resposta: RespostaRapida) => void;

// o campo mantém o foco: setas e Enter chegam pelo teclado do campo; clique escolhe direto
export function MenuDeRespostasRapidas({
  menu,
  aoEscolher,
}: {
  menu: MenuDeRespostas;
  aoEscolher: AoEscolher;
}) {
  const { consulta, opcoes } = menu;
  if (consulta.isPending) {
    return (
      <p role="status" className={AVISO}>
        Lendo as respostas rápidas…
      </p>
    );
  }
  if (consulta.isError)
    return <ErroDoMenu aoTentar={() => void consulta.refetch()} />;
  if (opcoes.length === 0) {
    return (
      <p role="status" className={AVISO}>
        {consulta.data.length === 0
          ? "Nenhuma resposta rápida. Crie em Configurações."
          : "Nenhuma resposta com esse título ou atalho."}
      </p>
    );
  }
  return (
    <ListaDeRespostas
      opcoes={opcoes}
      indice={menu.indice}
      aoEscolher={aoEscolher}
    />
  );
}

// a lista não carregou: o campo segue funcionando para digitar (regra 15)
function ErroDoMenu({ aoTentar }: { aoTentar: () => void }) {
  return (
    <p
      role="alert"
      className={cn(CAIXA, "flex items-center gap-2 px-3 py-2 text-sm")}
    >
      <span className="text-destructive">Não deu para carregar.</span>
      <button
        type="button"
        onMouseDown={(evento) => evento.preventDefault()}
        onClick={aoTentar}
        className="font-medium underline underline-offset-2"
      >
        Tentar de novo
      </button>
    </p>
  );
}

interface PropsDaLista {
  opcoes: RespostaRapida[];
  indice: number;
  aoEscolher: AoEscolher;
}

function ListaDeRespostas({ opcoes, indice, aoEscolher }: PropsDaLista) {
  return (
    <ul role="listbox" aria-label="Respostas rápidas" className={CAIXA}>
      {opcoes.map((resposta, i) => (
        <li
          key={resposta.id}
          role="option"
          aria-selected={i === indice}
          onMouseDown={(evento) => evento.preventDefault()}
          onClick={() => aoEscolher(resposta)}
          className={cn(
            "cursor-pointer rounded-lg px-3 py-2 hover:bg-pairar",
            i === indice && "bg-pairar",
          )}
        >
          <p className="flex items-baseline gap-2 text-sm">
            <span className="truncate font-medium">{resposta.titulo}</span>
            {resposta.atalho !== undefined && (
              <span className="shrink-0 text-xs text-muted-foreground">
                /{resposta.atalho}
              </span>
            )}
          </p>
          <p className="truncate text-xs text-muted-foreground">
            {resposta.texto}
          </p>
        </li>
      ))}
    </ul>
  );
}
