import { useDeferredValue, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { AgendaDaSemana } from "./agenda/agenda-da-semana";
import { useAudiencias, useProximaAudiencia, type FiltrosDaApi } from "../api/audiencias";
import { diaDe, inicioDoDia, proximoMes, somarDias } from "../datas";
import { FiltrosDasAudiencias, type Filtros, type Vista } from "./filtros-das-audiencias";
import { Icone } from "./icones";
import { ListaPorDia, ProximaAudiencia } from "./lista-por-dia";
import { ImportarPauta, PAUTA_RECEBIDA } from "./importar-pauta";
import { NovaAudiencia } from "./nova-audiencia";
import { NumerosDoTopo } from "./numeros-do-topo";
import { VistaDoMes } from "./vista-do-mes";

const INICIAIS: Filtros = { proximas: true, pendencias: false, busca: "" };
const CADASTRADA = "Audiência cadastrada! Barema de preparação montado automaticamente.";

// o recorte de datas: o mês inteiro na vista de mês, o dia escolhido nele, ou nenhum
function periodo(vista: Vista, mes: string, dia?: string): Pick<FiltrosDaApi, "de" | "ate"> {
  if (vista === "mes") {
    return { de: inicioDoDia(`${mes}-01`), ate: inicioDoDia(`${proximoMes(mes, 1)}-01`) };
  }
  if (dia !== undefined) return { de: inicioDoDia(dia), ate: inicioDoDia(somarDias(dia, 1)) };
  return {};
}

type Janela = "nova" | "pauta";

function Janelas(p: {
  aberta?: Janela;
  aoFechar: () => void;
  aoConcluir: (aviso: string) => void;
}) {
  if (p.aberta === "pauta") {
    return <ImportarPauta aoFechar={p.aoFechar} aoEnviar={() => p.aoConcluir(PAUTA_RECEBIDA)} />;
  }
  if (p.aberta === "nova") {
    return <NovaAudiencia aoFechar={p.aoFechar} aoCadastrar={() => p.aoConcluir(CADASTRADA)} />;
  }
  return null;
}

function Cabecalho() {
  const [aberta, setAberta] = useState<Janela>();
  const [aviso, setAviso] = useState<string>();
  return (
    <header className="space-y-3">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold">Audiências</h1>
          <p className="text-sm text-muted-foreground">
            Pauta, preparação do cliente e testemunhas
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variante="contorno" onClick={() => setAberta("pauta")}>
            Importar pauta
          </Button>
          <Button className="gap-1.5" onClick={() => setAberta("nova")}>
            <Icone nome="mais" /> Nova Audiência
          </Button>
        </div>
      </div>
      <NumerosDoTopo />
      {aviso !== undefined && (
        <p role="status" className="text-sm text-emerald-600 dark:text-emerald-400">
          {aviso}
        </p>
      )}
      <Janelas
        aberta={aberta}
        aoFechar={() => setAberta(undefined)}
        aoConcluir={(texto) => {
          setAberta(undefined);
          setAviso(texto);
        }}
      />
    </header>
  );
}

interface Recorte {
  filtros: Filtros;
  vista: Vista;
  mes: string;
  dia?: string;
}

function useLista({ filtros, vista, mes, dia }: Recorte) {
  const busca = useDeferredValue(filtros.busca.trim());
  return useAudiencias({
    tipo: filtros.tipo,
    status: filtros.status,
    advogado: filtros.advogado,
    proximas: filtros.proximas,
    pendencias: filtros.pendencias,
    busca: busca === "" ? undefined : busca,
    ...periodo(vista, mes, dia),
  });
}

interface Conteudo {
  recorte: Recorte;
  aoAbrir: (id: string) => void;
  aoMudarMes: (mes: string) => void;
  aoEscolherDia: (dia: string) => void;
}

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando audiências">
      <div className="space-y-2">
        {[0, 1, 2].map((i) => (
          <Esqueleto key={i} className="h-[74px] w-full" />
        ))}
      </div>
    </Carregando>
  );
}

function Vazio() {
  return (
    <div className="rounded-lg border bg-card">
      <EstadoVazio titulo="Nenhuma audiência encontrada">
        Ajuste os filtros ou cadastre uma nova audiência
      </EstadoVazio>
    </div>
  );
}

function Agenda({ recorte, aoAbrir }: Pick<Conteudo, "recorte" | "aoAbrir">) {
  const { filtros } = recorte;
  const busca = useDeferredValue(filtros.busca.trim());
  return (
    <AgendaDaSemana
      aoAbrirPagina={aoAbrir}
      filtros={{
        tipo: filtros.tipo,
        status: filtros.status,
        advogado: filtros.advogado,
        pendencias: filtros.pendencias,
        busca: busca === "" ? undefined : busca,
      }}
    />
  );
}

function Audiencias(p: Conteudo) {
  return p.recorte.vista === "agenda" ? <Agenda {...p} /> : <ListaOuMes {...p} />;
}

function ListaOuMes({ recorte, aoAbrir, aoMudarMes, aoEscolherDia }: Conteudo) {
  const lista = useLista(recorte);
  if (lista.isPending) return <Esqueletos />;
  if (lista.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as audiências. Confira a conexão e tente de novo."
        aoTentar={() => void lista.refetch()}
      />
    );
  }
  const { itens, total } = lista.data;
  if (recorte.vista === "mes") {
    return (
      <VistaDoMes
        itens={itens}
        mes={recorte.mes}
        aoMudarMes={aoMudarMes}
        aoEscolherDia={aoEscolherDia}
      />
    );
  }
  if (itens.length === 0) return <Vazio />;
  return (
    <>
      <ListaPorDia itens={itens} aoAbrir={aoAbrir} />
      {total > itens.length && (
        <p className="text-xs text-muted-foreground">
          Mostrando {itens.length} de {total}. Use os filtros para achar as outras.
        </p>
      )}
    </>
  );
}

function Proxima({ aoAbrir }: { aoAbrir: (id: string) => void }) {
  const proxima = useProximaAudiencia();
  return proxima.data === undefined ? null : (
    <ProximaAudiencia a={proxima.data} aoAbrir={aoAbrir} />
  );
}

export function TelaDeAudiencias({ aoAbrir }: { aoAbrir: (id: string) => void }) {
  const [recorte, setRecorte] = useState<Recorte>(() => ({
    filtros: INICIAIS,
    vista: "agenda",
    mes: diaDe(new Date()).slice(0, 7),
  }));
  const mudar = (mudanca: Partial<Recorte>) => setRecorte((atual) => ({ ...atual, ...mudanca }));
  return (
    <main className="min-w-0 space-y-4 p-2 md:p-4">
      <Cabecalho />
      <Proxima aoAbrir={aoAbrir} />
      <FiltrosDasAudiencias
        filtros={recorte.filtros}
        aoMudar={(m) => mudar({ filtros: { ...recorte.filtros, ...m } })}
        dia={recorte.dia}
        aoLimparDia={() => mudar({ dia: undefined })}
        vista={recorte.vista}
        aoMudarVista={(vista) => mudar({ vista })}
      />
      <Audiencias
        recorte={recorte}
        aoAbrir={aoAbrir}
        aoMudarMes={(mes) => mudar({ mes })}
        aoEscolherDia={(dia) => mudar({ dia, vista: "lista" })}
      />
    </main>
  );
}
