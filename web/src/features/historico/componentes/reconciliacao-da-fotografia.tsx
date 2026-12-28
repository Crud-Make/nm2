import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useReconciliacao } from "../api/permissoes";
import {
  CATEGORIAS,
  type Categoria,
  type ItemDaReconciliacao,
  type Reconciliacao,
} from "../api/tipos";
import { NOMES_DAS_CATEGORIAS, valorCru } from "../formatacao";
import { usePaginas } from "../paginas";
import { Filtro } from "./filtro";
import { NavegacaoDePaginas } from "./navegacao-de-paginas";

// spec 094, cenários 27 e 28: só leitura; a tela explica a diferença, não corrige
export function ReconciliacaoDaFotografia({ id }: { id: string }) {
  const [categoria, setCategoria] = useState<Categoria>();
  const paginas = usePaginas();
  const r = useReconciliacao(id, categoria, paginas.cursor);
  const escolher = (c: Categoria | undefined) => {
    setCategoria(c);
    paginas.reiniciar();
  };
  if (r.isPending)
    return (
      <Carregando rotulo="Cruzando a fotografia com as tarefas e o acervo">
        <Esqueleto className="h-40 w-full" />
      </Carregando>
    );
  if (r.isError) return <EstadoErro mensagem={r.error.message} aoTentar={() => void r.refetch()} />;
  return (
    <div className="space-y-3">
      <p className="text-sm text-muted-foreground">
        O histórico não precisa coincidir com as tarefas de hoje nem com o acervo. Nada aqui altera
        dados.
      </p>
      <Filtro
        rotulo="Categorias"
        valor={categoria}
        aoEscolher={escolher}
        opcoes={opcoes(r.data.resumo)}
      />
      <Lista itens={r.data.itens} />
      <NavegacaoDePaginas
        paginas={paginas}
        proximo={r.data.proximoCursor}
        carregando={r.isFetching}
      />
      <p className="font-mono text-xs break-all text-muted-foreground">
        Assinatura: {r.data.assinatura}
      </p>
    </div>
  );
}

function opcoes(resumo: Reconciliacao["resumo"]) {
  return [
    { valor: undefined, texto: "Todas" },
    ...CATEGORIAS.map((c) => ({ valor: c, texto: NOMES_DAS_CATEGORIAS[c], total: resumo[c] ?? 0 })),
  ];
}

function Lista({ itens }: { itens: ItemDaReconciliacao[] }) {
  if (itens.length === 0) return <EstadoVazio titulo="Nenhum ID nesta categoria" />;
  return (
    <ul className="divide-y border-y text-sm">
      {itens.map((item) => (
        <Item key={`${item.categoria}-${item.idExterno}`} item={item} />
      ))}
    </ul>
  );
}

function Item({ item }: { item: ItemDaReconciliacao }) {
  const divergencias = item.divergencias ?? [];
  return (
    <li className="space-y-1 py-2">
      <div className="flex flex-wrap gap-x-3">
        <span className="font-mono text-xs">{item.idExterno}</span>
        <span>{NOMES_DAS_CATEGORIAS[item.categoria]}</span>
        {item.categoria !== "em_todos" && (
          <span className="text-muted-foreground">{item.causa ?? "sem causa registrada"}</span>
        )}
      </div>
      {divergencias.length > 0 && (
        <table className="text-xs" aria-label={`Divergências de ${item.idExterno}`}>
          <thead className="text-left text-muted-foreground">
            <tr>
              <th className="pr-3 font-medium">Campo</th>
              <th className="pr-3 font-medium">Histórico</th>
              <th className="font-medium">Atual</th>
            </tr>
          </thead>
          <tbody>
            {divergencias.map((d) => (
              <tr key={d.campo}>
                <td className="pr-3 font-mono">{d.campo}</td>
                <td className="pr-3">{valorCru(d.historico)}</td>
                <td>{valorCru(d.atual)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </li>
  );
}
