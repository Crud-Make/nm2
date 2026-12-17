import { useState } from "react";

import { Button } from "@/ui/button";

import "./agenda/agenda.css";
import { useAudiencias } from "../api/audiencias";
import { diaDe, inicioDoDia, proximoMes } from "../datas";
import { AgendaDeAudiencias } from "./agenda/agenda-de-audiencias";
import { BlocoDoCaco } from "./caco/bloco-do-caco";
import { Icone } from "./icones";
import { ImportarPauta, PAUTA_RECEBIDA } from "./importar-pauta";
import { NovaAudiencia } from "./nova-audiencia";
import { PainelDoMes } from "./painel/painel-do-mes";

const CADASTRADA = "Audiência cadastrada! Barema de preparação montado automaticamente.";

// "nova" leva a data e hora escolhidas na agenda (aaaa-mm-ddThh:mm, em Brasília), se houver
type Janela = { tipo: "pauta" } | { tipo: "nova"; dataHora?: string };

function Janelas(p: {
  aberta?: Janela;
  aoFechar: () => void;
  aoConcluir: (aviso: string) => void;
}) {
  if (p.aberta?.tipo === "pauta") {
    return <ImportarPauta aoFechar={p.aoFechar} aoEnviar={() => p.aoConcluir(PAUTA_RECEBIDA)} />;
  }
  if (p.aberta?.tipo === "nova") {
    return (
      <NovaAudiencia
        dataHoraInicial={p.aberta.dataHora}
        aoFechar={p.aoFechar}
        aoCadastrar={() => p.aoConcluir(CADASTRADA)}
      />
    );
  }
  return null;
}

function Cabecalho(p: { aoAbrir: (j: Janela) => void; aviso?: string }) {
  return (
    <header className="space-y-2">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-xl font-semibold text-(--agenda-marinho) dark:text-(--agenda-cartao-texto)">
          Audiências
        </h1>
        <div className="flex items-center gap-2">
          <Button variante="contorno" onClick={() => p.aoAbrir({ tipo: "pauta" })}>
            Importar pauta
          </Button>
          <Button
            className="gap-1.5 bg-(--agenda-azul) text-(--agenda-destaque-texto) hover:bg-(--agenda-marinho)"
            onClick={() => p.aoAbrir({ tipo: "nova" })}
          >
            <Icone nome="mais" /> Nova audiência
          </Button>
        </div>
      </div>
      {p.aviso !== undefined && (
        <p role="status" className="text-sm text-(--agenda-azul)">
          {p.aviso}
        </p>
      )}
    </header>
  );
}

// o Caco recebe as agendadas que ainda faltam no mês corrente
function Caco({ mes }: { mes: string }) {
  const faltam = useAudiencias({
    proximas: true,
    ate: inicioDoDia(`${proximoMes(mes, 1)}-01`),
  });
  return <BlocoDoCaco audiencias={faltam.data?.itens ?? []} />;
}

// spec 080: cabeçalho, painel do mês com o Caco ao lado e a agenda
export function TelaDeAudiencias({ aoAbrir }: { aoAbrir: (id: string) => void }) {
  const [mesAtual] = useState(() => diaDe(new Date()).slice(0, 7));
  const [mes, setMes] = useState(mesAtual);
  const [aberta, setAberta] = useState<Janela>();
  const [aviso, setAviso] = useState<string>();
  return (
    <main className="agenda-audiencias min-w-0 space-y-5 p-2 md:p-4">
      <Cabecalho aoAbrir={setAberta} aviso={aviso} />
      <div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_380px]">
        <PainelDoMes mes={mes} aoMudar={setMes} />
        <Caco mes={mesAtual} />
      </div>
      <AgendaDeAudiencias
        aoAbrirPagina={aoAbrir}
        aoNovaEm={(dataHora) => setAberta({ tipo: "nova", dataHora })}
      />
      <Janelas
        aberta={aberta}
        aoFechar={() => setAberta(undefined)}
        aoConcluir={(texto) => {
          setAberta(undefined);
          setAviso(texto);
        }}
      />
    </main>
  );
}
