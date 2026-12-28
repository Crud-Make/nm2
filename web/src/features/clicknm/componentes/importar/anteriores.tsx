import type { UseQueryResult } from "@tanstack/react-query";

import type { Importacao } from "../../api/importacoes";
import { formatarData } from "../../datas";
import { ListaDoCadastro } from "../cadastros/partes-do-cadastro";
import { ROTULO_DO_ESTADO, rotuloDosEspacos } from "./textos";

interface Props {
  consulta: UseQueryResult<Importacao[]>;
  aberta: string | undefined;
  aoAbrir: (id: string) => void;
}

export function Anteriores({ consulta, aberta, aoAbrir }: Props) {
  return (
    <div className="flex flex-col gap-2">
      <h2 className="text-[14px] font-semibold">Importações anteriores</h2>
      <ListaDoCadastro
        consulta={consulta}
        carregando="Carregando as importações"
        erro="Não foi possível carregar as importações."
        vazio="Nenhuma importação ainda."
      >
        {(itens) =>
          itens.map((i) => (
            <LinhaDaImportacao
              key={i.id}
              importacao={i}
              aberta={aberta === i.id}
              aoAbrir={() => aoAbrir(i.id)}
            />
          ))
        }
      </ListaDoCadastro>
    </div>
  );
}

interface LinhaProps {
  importacao: Importacao;
  aberta: boolean;
  aoAbrir: () => void;
}

function LinhaDaImportacao({ importacao: i, aberta, aoAbrir }: LinhaProps) {
  return (
    <li className="border-b last:border-b-0">
      <button
        type="button"
        onClick={aoAbrir}
        aria-current={aberta ? "true" : undefined}
        className="flex h-10 w-full items-center gap-3 px-3 text-left text-[13px] hover:bg-pairar aria-[current]:bg-muted"
      >
        <span className="min-w-0 flex-1 truncate">{i.workspaceNome}</span>
        <span className="text-muted-foreground tabular-nums">{rotuloDosEspacos(i.espacoIds)}</span>
        <span className="text-muted-foreground">{ROTULO_DO_ESTADO[i.estado]}</span>
        <span className="text-muted-foreground tabular-nums">{formatarData(i.criadaEm, true)}</span>
      </button>
    </li>
  );
}
