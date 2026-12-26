import type { ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useCarteira,
  type FiltrosDaCarteira,
  type Foco,
  type PastaDaCarteira,
} from "../api/clientes";
import { MenuDaPasta } from "./apagar-pasta";
import { TituloDoRecorte } from "./barra-da-lista";
import { LinhaDaPasta } from "./linha-da-pasta";
import { Paginacao } from "./paginacao";

interface PropsDaCarteira {
  consulta: FiltrosDaCarteira & { pagina: number };
  // filtro, busca e ordem: na mesma faixa da paginação, para sobrar altura para as linhas
  barra: ReactNode;
  foco: Foco | undefined;
  aoVerTodas: () => void;
  comFiltro: boolean;
  aoLimpar: () => void;
  aoIr: (pagina: number) => void;
  aoApagar: ((p: PastaDaCarteira, deVez: boolean) => void) | undefined;
  aoAbrir: (id: string) => void;
}

// lista densa (spec 098): faixa com filtros, recorte e paginação, e linhas de 38 px
export function Carteira({ barra, ...p }: PropsDaCarteira) {
  const carteira = useCarteira(p.consulta);
  const total = carteira.data?.total ?? 0;
  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        {barra}
        <span className="flex-1" />
        {carteira.isSuccess && total > 0 && (
          <Paginacao pagina={p.consulta.pagina} total={total} aoIr={p.aoIr} />
        )}
      </div>
      {p.foco !== undefined && carteira.isSuccess && (
        <TituloDoRecorte
          foco={p.foco}
          total={total}
          aoVerTodas={p.aoVerTodas}
        />
      )}
      {carteira.isPending ? (
        <EsqueletoDaLista />
      ) : carteira.isError ? (
        <EstadoErro
          mensagem="Não foi possível carregar as pastas. Confira a conexão e tente de novo."
          aoTentar={() => void carteira.refetch()}
        />
      ) : carteira.data.itens.length === 0 ? (
        <SemPastas comFiltro={p.comFiltro} aoLimpar={p.aoLimpar} />
      ) : (
        <ListaDePastas
          itens={carteira.data.itens}
          aoApagar={p.aoApagar}
          aoAbrir={p.aoAbrir}
        />
      )}
    </div>
  );
}

interface PropsDaLista {
  itens: PastaDaCarteira[];
  aoApagar: ((p: PastaDaCarteira, deVez: boolean) => void) | undefined;
  aoAbrir: (id: string) => void;
}

// sem overflow-hidden: o menu de status da linha precisa sair da lista
function ListaDePastas({ itens, aoApagar, aoAbrir }: PropsDaLista) {
  const menu = (p: PastaDaCarteira) => (
    <MenuDaPasta pasta={p} aoAbrir={aoAbrir} aoApagar={aoApagar} />
  );
  return (
    <ul aria-label="Pastas" className="divide-y rounded-lg border bg-card">
      {itens.map((p) => (
        <LinhaDaPasta key={p.id} pasta={p} menu={menu(p)} aoAbrir={aoAbrir} />
      ))}
    </ul>
  );
}

function EsqueletoDaLista() {
  return (
    <Carregando rotulo="Carregando pastas">
      <div className="divide-y rounded-lg border">
        {[1, 2, 3, 4, 5, 6].map((i) => (
          <div key={i} className="flex h-[38px] items-center px-3">
            <Esqueleto className="h-4 w-full" />
          </div>
        ))}
      </div>
    </Carregando>
  );
}

function SemPastas({
  comFiltro,
  aoLimpar,
}: {
  comFiltro: boolean;
  aoLimpar: () => void;
}) {
  return (
    <div className="flex flex-col items-center gap-1.5 rounded-lg border border-dashed py-12 text-center">
      <p className="text-[13px] font-medium">
        {comFiltro ? "Nenhum cliente encontrado" : "Nenhum cliente ainda"}
      </p>
      <p className="text-xs text-muted-foreground">
        {comFiltro
          ? "Ajuste os filtros para ver mais resultados"
          : "Cadastre o primeiro cliente"}
      </p>
      {comFiltro && (
        <Button
          variante="contorno"
          className="mt-1 h-7 text-xs"
          onClick={aoLimpar}
        >
          Limpar filtros
        </Button>
      )}
    </div>
  );
}
