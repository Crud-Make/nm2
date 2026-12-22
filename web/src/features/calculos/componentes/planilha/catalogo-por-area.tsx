import { EstadoErro, Esqueleto } from "@/ui/estado";

import {
  tipoCalculavel,
  useTiposDeCalculo,
  type AreaDoCalculo,
  type TipoDeCalculo,
} from "../../api/planilha";
import { AREAS, NOME_DA_AREA, O_QUE_CALCULA, PREVISTAS } from "./areas";
import { CHIP_ATENCAO, TITULO_DE_SECAO } from "./visual";

type Props = { aoAbrir: (tipo: string) => void };

/*
 * Início de Cálculos (design.md §1): o catálogo do servidor por área do direito, uma linha por
 * tipo. O que ainda não calcula fica na lista, dito com todas as letras e sem clique.
 */
export function CatalogoPorArea({ aoAbrir }: Props) {
  const catalogo = useTiposDeCalculo();
  if (catalogo.isPending) {
    return (
      <div role="status" aria-label="Carregando os tipos de cálculo" className="space-y-2">
        {[0, 1, 2, 3, 4].map((i) => (
          <Esqueleto key={i} className="h-10 w-full" />
        ))}
      </div>
    );
  }
  if (catalogo.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os tipos de cálculo."
        aoTentar={() => void catalogo.refetch()}
      />
    );
  }
  const itens = catalogo.data.itens;
  return (
    <div className="space-y-6">
      {itens.some((t) => t.situacao === "em_conferencia") && (
        <p className="text-xs text-muted-foreground">
          <span className={CHIP_ATENCAO}>em conferência</span> ainda sem gabarito oficial; confira o
          valor antes de juntar ao processo.
        </p>
      )}
      {AREAS.map((area) => (
        <Area key={area} area={area} itens={itens} aoAbrir={aoAbrir} />
      ))}
    </div>
  );
}

type PropsDaArea = { area: AreaDoCalculo; itens: TipoDeCalculo[]; aoAbrir: Props["aoAbrir"] };

function Area({ area, itens, aoAbrir }: PropsDaArea) {
  const tipos = itens.filter((t) => t.area === area);
  const previstas = (PREVISTAS[area] ?? []).filter((n) => !tipos.some((t) => n.startsWith(t.nome)));
  if (tipos.length === 0 && previstas.length === 0) return null;
  return (
    <section aria-labelledby={`area-${area}`}>
      <h2 id={`area-${area}`} className={TITULO_DE_SECAO}>
        {NOME_DA_AREA[area]}
      </h2>
      <ul className="mt-2 divide-y border-y">
        {tipos.map((t) => (
          <LinhaDoTipo key={t.tipo} tipo={t} aoAbrir={aoAbrir} />
        ))}
        {previstas.map((nome) => (
          <LinhaParada key={nome} nome={nome} motivo="Ainda não construído" />
        ))}
      </ul>
    </section>
  );
}

const GRADE =
  "grid w-full items-baseline gap-x-6 gap-y-0.5 px-2 py-2.5 text-left md:grid-cols-[15rem_minmax(0,1fr)_auto]";

function LinhaDoTipo({ tipo: t, aoAbrir }: { tipo: TipoDeCalculo; aoAbrir: Props["aoAbrir"] }) {
  if (tipoCalculavel(t.tipo) === null) {
    return <LinhaParada nome={t.nome} motivo="Ainda não calcula pela tela" />;
  }
  return (
    <li>
      <button
        type="button"
        onClick={() => aoAbrir(t.tipo)}
        className={`${GRADE} rounded-sm hover:bg-pairar focus-visible:outline-2 focus-visible:outline-(--calc-acento)`}
      >
        <span className="text-sm font-medium">{t.nome}</span>
        <span className="text-[13px] text-muted-foreground md:truncate">
          {O_QUE_CALCULA[t.tipo] ?? `Planilha de ${t.nome.toLowerCase()}.`}
        </span>
        <span className="md:text-right">
          {t.situacao === "em_conferencia" && <span className={CHIP_ATENCAO}>em conferência</span>}
        </span>
      </button>
    </li>
  );
}

function LinhaParada({ nome, motivo }: { nome: string; motivo: string }) {
  return (
    <li className={GRADE}>
      <span className="text-sm text-muted-foreground">{nome}</span>
      <span className="text-[13px] text-muted-foreground">{motivo}</span>
      <span />
    </li>
  );
}
