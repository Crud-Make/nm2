import { EstadoErro, Esqueleto } from "@/ui/estado";

import { type ResultadoDaBusca, useBuscaPorTexto } from "../api/busca";
import { ListaDeResultados } from "./lista-de-resultados";

interface Props {
  termo: string;
  aoAbrir: (r: ResultadoDaBusca) => void;
  aoInvestigar: () => void;
}

// os quatro estados da busca comum: procurando, falhou, nada, lista
export function ResultadosDoTexto({ termo, aoAbrir, aoInvestigar }: Props) {
  return (
    <>
      <Estados termo={termo} aoAbrir={aoAbrir} />
      <button
        type="button"
        onClick={aoInvestigar}
        className="mt-1 w-full truncate rounded-md px-2 py-2 text-left text-xs text-primary hover:bg-pairar"
      >
        Investigar "{termo}" com a IA: ela lê os trechos e responde citando onde achou
      </button>
    </>
  );
}

function Estados({ termo, aoAbrir }: Omit<Props, "aoInvestigar">) {
  const busca = useBuscaPorTexto(termo);
  if (busca.isPending) {
    return (
      <div role="status" aria-label="Procurando" className="flex flex-col gap-2 p-2">
        <Esqueleto className="h-4 w-2/3" />
        <Esqueleto className="h-4 w-1/2" />
      </div>
    );
  }
  if (busca.isError) {
    return <EstadoErro mensagem="A pesquisa falhou." aoTentar={() => void busca.refetch()} />;
  }
  if (busca.data.length === 0) {
    return (
      <div className="p-2">
        <p className="text-sm">Nada com "{termo}".</p>
        <p className="mt-1 text-xs text-muted-foreground">
          Procurei em contatos, processos, conversas e tarefas.
        </p>
      </div>
    );
  }
  return <ListaDeResultados resultados={busca.data} aoAbrir={aoAbrir} />;
}
