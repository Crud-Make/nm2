import { useDeferredValue, useEffect, useState, type ReactNode } from "react";

import { Button } from "@/ui/button";

import {
  useCarteira,
  type FiltrosDaCarteira,
  type Foco,
  type Ordem,
  type PastaDaCarteira,
} from "../api/clientes";
import { SeletorDeOrdem } from "./barra-da-lista";
import { CartoesDoTopo } from "./cartoes-do-topo";
import { ConfirmarApagar } from "./apagar-pasta";
import {
  BotaoDeFiltros,
  CampoDeBusca,
  contarFiltros,
  type ContagemDeAreas,
  type Filtros,
} from "./filtros-da-carteira";
import { Icone } from "./icones";
import { GerenciarBaremas } from "./gerenciar-baremas";
import { Carteira } from "./lista-de-pastas";
import { NovaPastaDoCliente } from "./nova-pasta";
import { BarraDePastas } from "./barra-de-pastas";
import { BotaoDoCaco } from "./caco-da-controladoria";
import { NovidadesDoCaco } from "./novidades-do-caco";
import { marcarNovidadesVistas } from "../api/novidades";

function useRecorte() {
  const [busca, setBusca] = useState("");
  const [foco, setFoco] = useState<Foco>();
  const [ordem, setOrdem] = useState<Ordem>("nome");
  const [filtros, setFiltros] = useState<Filtros>({});
  const [grupo, setGrupo] = useState<string>();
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
    foco,
    grupo,
    ordem: ordem === "nome" ? undefined : ordem,
    pagina,
  };
  const limpar = () => (
    setFiltros({}),
    setGrupo(undefined),
    setFoco(undefined),
    setBusca(""),
    setPagina(1)
  );
  const comFiltro =
    contarFiltros(filtros) > 0 ||
    foco !== undefined ||
    grupo !== undefined ||
    termo !== "";
  return {
    busca,
    foco,
    grupo,
    ordem,
    filtros,
    consulta,
    comFiltro,
    limpar,
    setPagina,
    mudarBusca: naPrimeira(setBusca),
    mudarFoco: naPrimeira(setFoco),
    mudarGrupo: naPrimeira(setGrupo),
    mudarOrdem: naPrimeira(setOrdem),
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

export function TelaDaControladoria({
  admin,
  aoAbrir,
  caco,
  usuarioId,
}: PropsDaTela) {
  // abrir a Controladoria zera o contador do menu
  useEffect(() => marcarNovidadesVistas(usuarioId), [usuarioId]);
  const r = useRecorte();
  const contagem = useContagemDeAreas(r.consulta);
  const [novaPasta, setNovaPasta] = useState(false);
  const [paraApagar, setParaApagar] = useState<{
    pasta: PastaDaCarteira;
    deVez: boolean;
  }>();
  return (
    <main className="min-w-0 space-y-3 px-2 py-3 md:px-4">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <Titulo />
        <div className="flex items-center gap-2">
          {admin && <AcoesDoAdmin aoNovoCliente={() => setNovaPasta(true)} />}
          <BotaoDoCaco chat={caco} />
        </div>
      </header>
      <CartoesDoTopo foco={r.foco} aoFocar={r.mudarFoco} />
      <NovidadesDoCaco aoAbrir={aoAbrir} usuarioId={usuarioId} />
      <section aria-label="Clientes" className="space-y-2">
        <BarraDePastas
          grupo={r.grupo}
          aoEscolher={r.mudarGrupo}
          admin={admin}
        />
        <Carteira
          barra={
            <>
              <BotaoDeFiltros
                filtros={r.filtros}
                aoMudar={r.mudarFiltros}
                contagem={contagem}
              />
              <CampoDeBusca valor={r.busca} aoMudar={r.mudarBusca} />
              <SeletorDeOrdem ordem={r.ordem} aoMudar={r.mudarOrdem} />
            </>
          }
          consulta={r.consulta}
          foco={r.foco}
          aoVerTodas={() => r.mudarFoco(undefined)}
          comFiltro={r.comFiltro}
          aoLimpar={r.limpar}
          aoIr={r.setPagina}
          aoApagar={
            admin
              ? (pasta, deVez) => setParaApagar({ pasta, deVez })
              : undefined
          }
          aoAbrir={aoAbrir}
        />
      </section>
      {novaPasta && (
        <NovaPastaDoCliente
          aoFechar={() => setNovaPasta(false)}
          aoCriar={aoAbrir}
          grupo={r.grupo}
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
function AcoesDoAdmin({ aoNovoCliente }: { aoNovoCliente: () => void }) {
  const [baremas, setBaremas] = useState(false);
  return (
    <>
      <Button
        variante="contorno"
        className="size-8 px-0"
        aria-label="Gerenciar baremas"
        title="Gerenciar baremas"
        onClick={() => setBaremas(true)}
      >
        <Icone nome="prancheta" />
      </Button>
      <Button className="h-8 gap-1.5 px-3 text-[13px]" onClick={aoNovoCliente}>
        <Icone nome="mais" /> Novo cliente
      </Button>
      {baremas && <GerenciarBaremas aoFechar={() => setBaremas(false)} />}
    </>
  );
}

function Titulo() {
  return (
    <div className="flex flex-wrap items-baseline gap-x-3 gap-y-0.5">
      <h1 className="flex items-center gap-2 self-center text-xl font-semibold">
        <Icone nome="pasta" classe="size-5 text-primary" /> Controladoria
      </h1>
      <p className="text-xs text-muted-foreground">
        A pasta de cada cliente: documentos, audiências e prazos
      </p>
    </div>
  );
}
