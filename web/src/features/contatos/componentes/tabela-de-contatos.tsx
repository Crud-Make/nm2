import { Button } from "@/ui/button";

import type { ContatoDaLista, useContatos } from "../api/contatos";
import { LinhaDoContato } from "./linha-do-contato";

interface Props {
  contatos: ContatoDaLista[];
  consulta: ReturnType<typeof useContatos>;
  aoAbrir: (conversaId: string) => void;
}

// largura fixa por coluna: as linhas ficam alinhadas e o texto longo corta com "…"
const COLUNAS = [
  { nome: "Nome", largura: "w-[28%]" },
  { nome: "Canal", largura: "w-[88px]" },
  { nome: "Telefone", largura: "w-[168px]" },
  { nome: "Etiquetas", largura: "" },
  { nome: "Etapa", largura: "w-[17%]" },
  { nome: "Última atividade", largura: "w-[120px]" },
];

function Cabecalho() {
  return (
    <thead>
      <tr className="h-8 bg-muted/40 text-left text-xs text-muted-foreground">
        {COLUNAS.map((c) => (
          <th
            key={c.nome}
            className={`${c.largura} pr-3 font-medium first:pl-3 last:text-right`}
          >
            {c.nome}
          </th>
        ))}
      </tr>
    </thead>
  );
}

export function TabelaDeContatos({ contatos, consulta, aoAbrir }: Props) {
  return (
    <div className="space-y-2">
      <div className="overflow-x-auto rounded-md border">
        <table className="w-full min-w-[860px] table-fixed text-[13px]">
          <Cabecalho />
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
          className="h-8 text-[13px]"
          disabled={consulta.isFetchingNextPage}
          onClick={() => void consulta.fetchNextPage()}
        >
          {consulta.isFetchingNextPage ? "Carregando…" : "Carregar mais"}
        </Button>
      )}
    </div>
  );
}
