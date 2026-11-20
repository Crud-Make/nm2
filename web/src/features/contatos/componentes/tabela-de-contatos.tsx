import { Button } from "@/ui/button";

import type { ContatoDaLista, useContatos } from "../api/contatos";
import { LinhaDoContato } from "./linha-do-contato";

interface Props {
  contatos: ContatoDaLista[];
  consulta: ReturnType<typeof useContatos>;
  aoAbrir: (conversaId: string) => void;
}

const COLUNAS = ["Nome", "Canal", "Telefone", "Etiquetas", "Etapa", "Última atividade"];

export function TabelaDeContatos({ contatos, consulta, aoAbrir }: Props) {
  return (
    <div className="space-y-3">
      <div className="overflow-x-auto border-b">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-xs text-muted-foreground">
              {COLUNAS.map((c) => (
                <th key={c} className="py-2 pr-4 font-medium first:pl-3 last:pr-3 last:text-right">
                  {c}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {contatos.map((c) => (
              <LinhaDoContato key={c.id} contato={c} aoAbrir={aoAbrir} />
            ))}
          </tbody>
        </table>
      </div>
      {consulta.isFetchNextPageError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível carregar mais contatos.
        </p>
      )}
      {consulta.hasNextPage && (
        <Button
          variante="contorno"
          disabled={consulta.isFetchingNextPage}
          onClick={() => void consulta.fetchNextPage()}
        >
          {consulta.isFetchingNextPage ? "Carregando…" : "Carregar mais"}
        </Button>
      )}
    </div>
  );
}
