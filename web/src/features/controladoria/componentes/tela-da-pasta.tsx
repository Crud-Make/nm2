import { cn } from "cn";
import { useState, type ComponentType } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePasta, type Pasta } from "../api/pasta";
import { AbaAnexosEBarema } from "./aba-anexos-e-barema";
import { AbaFinanceiro } from "./aba-financeiro";
import { AbaMinutoNM } from "./aba-minutonm";
import { AbaProcessos } from "./aba-processos";
import { AbaProducaoJuridica } from "./aba-producao-juridica";
import { AbaWhatsApp } from "./aba-whatsapp";
import { CabecalhoDaDemanda } from "./cabecalho-da-demanda";
import { DadosPessoais } from "./dados-pessoais";
import { Icone } from "./icones";
import { AINDA_NAO, Visao360 } from "./visao-360";

// ordem do NM ONE (ClientePastaPage.tsx:220-230, cenário 21)
const ABAS = [
  "Visão 360º",
  "Dados Pessoais",
  "Anexos & Barema",
  "Produção Jurídica",
  "Processos",
  "Agenda",
  "Financeiro",
  "WhatsApp",
  "MinutoNM",
] as const;
type Aba = (typeof ABAS)[number];
const LIGADAS = new Set<Aba>([
  "Visão 360º",
  "Dados Pessoais",
  "Anexos & Barema",
  "Produção Jurídica",
  "Processos",
  "Financeiro",
  "WhatsApp",
  "MinutoNM",
]);

// o que é de outra feature vem de quem monta a tela: ligações (spec 050) e minutas (spec 019)
type DoContato = ComponentType<{ contatoId: string }>;

interface DaRota {
  ligacoes: DoContato;
  minutas: DoContato;
}

interface Props extends DaRota {
  id: string;
  aoVoltar: () => void;
}

export function TelaDaPasta({ id, ligacoes, minutas, aoVoltar }: Props) {
  const pasta = usePasta(id);
  return (
    <main className="min-w-0 space-y-4 p-2 md:p-4">
      <Button variante="fantasma" className="-ml-2 h-8 gap-1.5" onClick={aoVoltar}>
        <Icone nome="anterior" /> Voltar para a lista de clientes
      </Button>
      {pasta.isPending ? (
        <Carregando rotulo="Carregando pasta">
          <Esqueleto className="h-12 w-2/3" />
          <Esqueleto className="mt-4 h-40" />
        </Carregando>
      ) : pasta.isError ? (
        ehStatus(pasta.error, 404) ? (
          // de outro escritório, arquivada ou inexistente: a mesma frase (cenário 23)
          <EstadoVazio titulo="Pasta não encontrada">
            Ela pode ter sido apagada ou o link está errado.
          </EstadoVazio>
        ) : (
          <EstadoErro
            mensagem="Não foi possível abrir a pasta. Confira a conexão e tente de novo."
            aoTentar={() => void pasta.refetch()}
          />
        )
      ) : (
        <ConteudoDaPasta pasta={pasta.data} ligacoes={ligacoes} minutas={minutas} />
      )}
    </main>
  );
}

function ConteudoDaPasta({ pasta, ligacoes, minutas }: DaRota & { pasta: Pasta }) {
  const [aba, setAba] = useState<Aba>("Visão 360º");
  return (
    <>
      <CabecalhoDaDemanda key={pasta.id} pasta={pasta} />
      <div role="tablist" className="flex gap-1 overflow-x-auto border-b">
        {ABAS.map((a) => (
          <button
            key={a}
            type="button"
            role="tab"
            aria-selected={a === aba}
            onClick={() => setAba(a)}
            className={cn(
              "-mb-px shrink-0 border-b-2 px-3 py-2 text-xs",
              a === aba
                ? "border-primary font-medium text-foreground"
                : "border-transparent text-muted-foreground hover:text-foreground",
            )}
          >
            {a}
          </button>
        ))}
      </div>
      <div role="tabpanel" aria-label={aba}>
        {aba === "Visão 360º" && <AbaVisao360 pasta={pasta} ligacoes={ligacoes} />}
        {aba === "Dados Pessoais" && <DadosPessoais pasta={pasta} />}
        {aba === "Anexos & Barema" && <AbaAnexosEBarema pastaId={pasta.id} />}
        {aba === "Produção Jurídica" && <AbaProducaoJuridica pasta={pasta} />}
        {aba === "Processos" && <AbaProcessos pasta={pasta} />}
        {aba === "Financeiro" && <AbaFinanceiro pastaId={pasta.id} />}
        {aba === "WhatsApp" && <AbaWhatsApp pasta={pasta} />}
        {aba === "MinutoNM" && <AbaMinutoNM pasta={pasta} minutas={minutas} />}
        {!LIGADAS.has(aba) && <EstadoVazio titulo={AINDA_NAO} />}
      </div>
    </>
  );
}

function AbaVisao360({ pasta, ligacoes: Historico }: { pasta: Pasta; ligacoes: DoContato }) {
  return (
    <>
      <Visao360 pasta={pasta} />
      {pasta.contatos.map((c) => (
        <div key={c.id} className="mt-4">
          <Historico contatoId={c.id} />
        </div>
      ))}
    </>
  );
}
