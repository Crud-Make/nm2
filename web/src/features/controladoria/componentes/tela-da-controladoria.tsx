import { useDeferredValue, useEffect, useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useCarteira,
  type FiltrosDaCarteira,
  type PastaDaCarteira,
} from "../api/clientes";
import { ConfirmarApagar, MenuDaPasta } from "./apagar-pasta";
import {
  BotaoDeFiltros,
  CampoDeBusca,
  contarFiltros,
  type ContagemDeAreas,
  type Filtros,
} from "./filtros-da-carteira";
import { Icone } from "./icones";
import { GerenciarBaremas } from "./gerenciar-baremas";
import { LinhaDaPasta, PastaNaGrade } from "./linha-da-pasta";
import { NovaPastaDoCliente } from "./nova-pasta";
import { NumerosDoTopo, type Foco } from "./numeros-do-topo";
import { Paginacao } from "./paginacao";
import { TrocaDeVisao, type Visao } from "./troca-de-visao";
import { BotaoDoCaco } from "./caco-da-controladoria";
import { NovidadesDoCaco } from "./novidades-do-caco";
import { marcarNovidadesVistas } from "../api/novidades";

function useRecorte() {
  const [busca, setBusca] = useState("");
  const [foco, setFoco] = useState<Foco>("todos");
  const [filtros, setFiltros] = useState<Filtros>({});
  const [pagina, setPagina] = useState(1);
  const termo = useDeferredValue(busca.trim());
  // trocar filtro, busca ou foco volta à página 1 (cenário 5)
  const naPrimeira =
    <T,>(definir: (v: T) => void) =>
    (v: T) => {
      definir(v);
      setPagina(1);
    };
  const consulta: FiltrosDaCarteira & { pagina: number } = {
    ...filtros,
    busca: termo === "" ? undefined : termo,
    foco: foco === "todos" ? undefined : foco,
    pagina,
  };
  const limpar = () => (
    setFiltros({}),
    setFoco("todos"),
    setBusca(""),
    setPagina(1)
  );
  const comFiltro =
    contarFiltros(filtros) > 0 || foco !== "todos" || termo !== "";
  return {
    busca,
    foco,
    filtros,
    consulta,
    comFiltro,
    limpar,
    setPagina,
    mudarBusca: naPrimeira(setBusca),
    mudarFoco: naPrimeira(setFoco),
    mudarFiltros: naPrimeira(setFiltros),
  };
}

interface PropsDaTela {
  admin: boolean;
  aoAbrir: (id: string) => void;
  // o chat do Caco (features/chat), montado pela rota (spec 077, 4b)
  caco: ReactNode;
  usuarioId: string;
}

// a contagem por área vem da mesma lista sem o filtro de área (fica no cache ao escolher uma)
function useContagemDeAreas(consulta: FiltrosDaCarteira & { pagina: number }) {
  const { data } = useCarteira({ ...consulta, area: undefined });
  if (data === undefined) return undefined;
  const porArea = new Map<string, number>();
  for (const p of data.itens)
    porArea.set(p.area, (porArea.get(p.area) ?? 0) + 1);
  return { total: data.itens.length, porArea } satisfies ContagemDeAreas;
}

export function TelaDaControladoria({ admin, aoAbrir, caco, usuarioId }: PropsDaTela) {
  // abrir a Controladoria zera o contador do menu
  useEffect(() => marcarNovidadesVistas(usuarioId), [usuarioId]);
  const r = useRecorte();
  const contagem = useContagemDeAreas(r.consulta);
  const [visao, setVisao] = useState<Visao>("lista");
  const [novaPasta, setNovaPasta] = useState(false);
  const [paraApagar, setParaApagar] = useState<{ pasta: PastaDaCarteira; deVez: boolean }>();
  return (
    <main className="min-w-0 space-y-4 p-2 md:p-4">
      <header className="space-y-3">
        <Titulo />
        <div className="flex flex-wrap items-center gap-2">
          <CampoDeBusca valor={r.busca} aoMudar={r.mudarBusca} />
          <BotaoDeFiltros
            filtros={r.filtros}
            aoMudar={r.mudarFiltros}
            contagem={contagem}
          />
          <TrocaDeVisao visao={visao} aoTrocar={setVisao} />
          {admin && <AcoesDoAdmin aoNovaPasta={() => setNovaPasta(true)} />}
          <BotaoDoCaco chat={caco} />
        </div>
        <NumerosDoTopo foco={r.foco} aoFocar={r.mudarFoco} />
      </header>
      <NovidadesDoCaco aoAbrir={aoAbrir} usuarioId={usuarioId} />
      <Carteira
        consulta={r.consulta}
        visao={visao}
        comFiltro={r.comFiltro}
        aoLimpar={r.limpar}
        aoIr={r.setPagina}
        aoApagar={
          admin ? (pasta, deVez) => setParaApagar({ pasta, deVez }) : undefined
        }
        aoAbrir={aoAbrir}
      />
      {novaPasta && (
        <NovaPastaDoCliente
          aoFechar={() => setNovaPasta(false)}
          aoCriar={aoAbrir}
        />
      )}
      {paraApagar !== undefined && (
        <ConfirmarApagar
          pasta={paraApagar.pasta}
          deVez={paraApagar.deVez}
          aoFechar={() => setParaApagar(undefined)}
        />
      )}
    </main>
  );
}

// botões do topo do NM ONE (ControladoriaPage.tsx:390-396), só para o admin
function AcoesDoAdmin({ aoNovaPasta }: { aoNovaPasta: () => void }) {
  const [baremas, setBaremas] = useState(false);
  return (
    <>
      <Button
        variante="contorno"
        className="size-9 px-0"
        aria-label="Gerenciar baremas"
        title="Gerenciar baremas"
        onClick={() => setBaremas(true)}
      >
        <Icone nome="prancheta" />
      </Button>
      <Button className="h-9 gap-1.5" onClick={aoNovaPasta}>
        <Icone nome="mais" /> Nova Pasta
      </Button>
      {baremas && <GerenciarBaremas aoFechar={() => setBaremas(false)} />}
    </>
  );
}

interface PropsDaCarteira {
  consulta: FiltrosDaCarteira & { pagina: number };
  visao: Visao;
  comFiltro: boolean;
  aoLimpar: () => void;
  aoIr: (pagina: number) => void;
  aoApagar: ((p: PastaDaCarteira, deVez: boolean) => void) | undefined;
  aoAbrir: (id: string) => void;
}

function Carteira({
  consulta,
  visao,
  comFiltro,
  aoLimpar,
  aoIr,
  aoApagar,
  aoAbrir,
}: PropsDaCarteira) {
  const carteira = useCarteira(consulta);
  if (carteira.isPending) return <EsqueletoDaLista />;
  if (carteira.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as pastas. Confira a conexão e tente de novo."
        aoTentar={() => void carteira.refetch()}
      />
    );
  }
  if (carteira.data.itens.length === 0) {
    return <SemPastas comFiltro={comFiltro} aoLimpar={aoLimpar} />;
  }
  return (
    <>
      <ListaDePastas
        itens={carteira.data.itens}
        visao={visao}
        aoApagar={aoApagar}
        aoAbrir={aoAbrir}
      />
      <Paginacao
        pagina={consulta.pagina}
        total={carteira.data.total}
        aoIr={aoIr}
      />
    </>
  );
}

interface PropsDaLista {
  itens: PastaDaCarteira[];
  visao: Visao;
  aoApagar: ((p: PastaDaCarteira, deVez: boolean) => void) | undefined;
  aoAbrir: (id: string) => void;
}

// sem overflow-hidden: o menu de status da linha precisa sair da lista
function ListaDePastas({ itens, visao, aoApagar, aoAbrir }: PropsDaLista) {
  const menu = (p: PastaDaCarteira) => (
    <MenuDaPasta pasta={p} aoAbrir={aoAbrir} aoApagar={aoApagar} />
  );
  if (visao === "lista") {
    return (
      <ul aria-label="Pastas" className="divide-y rounded-xl border">
        {itens.map((p) => (
          <LinhaDaPasta key={p.id} pasta={p} menu={menu(p)} aoAbrir={aoAbrir} />
        ))}
      </ul>
    );
  }
  return (
    <ul
      aria-label="Pastas"
      className="grid grid-cols-[repeat(auto-fill,minmax(190px,1fr))] gap-x-4 gap-y-5"
    >
      {itens.map((p) => (
        <PastaNaGrade key={p.id} pasta={p} menu={menu(p)} aoAbrir={aoAbrir} />
      ))}
    </ul>
  );
}

function EsqueletoDaLista() {
  return (
    <Carregando rotulo="Carregando pastas">
      <div className="divide-y rounded-xl border">
        {[1, 2, 3, 4].map((i) => (
          <Esqueleto key={i} className="m-3 h-7" />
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
    <div className="flex flex-col items-center gap-2 rounded-xl border border-dashed py-20 text-center">
      <p className="font-medium">Nenhuma pasta encontrada</p>
      <p className="text-sm text-muted-foreground">
        {comFiltro
          ? "Ajuste os filtros para ver mais resultados"
          : "Cadastre a primeira pasta de cliente"}
      </p>
      {comFiltro && (
        <Button variante="contorno" className="mt-2 h-8" onClick={aoLimpar}>
          Limpar filtros
        </Button>
      )}
    </div>
  );
}

function Titulo() {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <h1 className="flex items-center gap-2 text-lg font-semibold">
        <Icone nome="pasta" classe="size-5 text-primary" /> Controladoria
      </h1>
      <p className="text-sm text-muted-foreground">
        A pasta de cada cliente: documentos, audiências e prazos
      </p>
    </div>
  );
}
