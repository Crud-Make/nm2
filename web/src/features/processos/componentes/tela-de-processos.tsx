import { cn } from "cn";
import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { EstadoVazio } from "@/ui/estado";

import { areaEfetiva, type Area, type BuscaDeProcessos } from "../busca";
import { CadastroDeProcesso } from "./cadastro";
import { FichaDoProcesso } from "./ficha";
import { FiltrosDeProcessos } from "./filtros";
import { Jurimetria } from "./jurimetria";
import { ListaDeProcessos } from "./lista";
import { PainelDeMovimentacoes } from "./painel-de-movimentacoes";
import { ProtocoloInteligente } from "./protocolo-inteligente";
import { PrazosEAudiencias, type OrigemDaManifestacao } from "./prazos-e-audiencias";
import { Trilho } from "./trilho";

interface Props {
  busca: BuscaDeProcessos;
  aoMudar: (mudanca: Partial<BuscaDeProcessos>) => void;
}

export function TelaDeProcessos(p: {
  busca: BuscaDeProcessos;
  aoNavegar: (busca: BuscaDeProcessos) => void;
  movimentacoes: ReactNode;
  emails: ReactNode;
  aoManifestar: (origem: OrigemDaManifestacao) => void;
}) {
  const { busca } = p;
  const aoMudar = (mudanca: Partial<BuscaDeProcessos>) => p.aoNavegar({ ...busca, ...mudanca });
  const area = areaEfetiva(busca);
  const escolher = (proxima: Area) =>
    aoMudar({
      area: proxima === "emails" ? undefined : proxima,
      aba: proxima === "emails" ? "emails" : undefined,
      aberto: undefined,
      novo: undefined,
    });
  return (
    <main className="flex h-full flex-col gap-3 px-2 pt-3 pb-4 md:px-4">
      <Trilho area={area} aoEscolher={escolher} />
      {area === "painel" && (
        <PainelDeMovimentacoes periodo={busca.periodo ?? "30"} aoNavegar={aoMudar} />
      )}
      {area === "processos" && <AreaDeProcessos busca={busca} aoMudar={aoMudar} />}
      {area === "movimentacoes" && (
        <AbaDeMovimentacoes busca={busca}>{p.movimentacoes}</AbaDeMovimentacoes>
      )}
      {area === "prazos" && <PrazosEAudiencias aoNavegar={aoMudar} aoManifestar={p.aoManifestar} />}
      {area === "jurimetria" && <Jurimetria />}
      {area === "emails" && p.emails}
    </main>
  );
}

function AbaDeMovimentacoes({ busca, children }: { busca: BuscaDeProcessos; children: ReactNode }) {
  const recorte =
    busca.leitura === "naoLidas"
      ? "Mostrando as que ainda não foram lidas"
      : busca.prazo === "com"
        ? "Mostrando as que têm prazo"
        : "Todas as movimentações";
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2">
      <p className="px-1 text-xs text-muted-foreground">{recorte}</p>
      {children}
    </div>
  );
}

function Cabecalho(p: { aoProtocolo: () => void; aoCadastrar: () => void }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      <h1 className="text-xl font-semibold">Processos</h1>
      <div className="flex gap-2">
        <Button variante="contorno" onClick={p.aoProtocolo}>
          Protocolo inteligente
        </Button>
        <Button onClick={p.aoCadastrar}>Cadastrar processo</Button>
      </div>
    </div>
  );
}

function AreaDeProcessos({ busca, aoMudar }: Props) {
  const [protocolo, setProtocolo] = useState(false);
  const mudar = (mudanca: Partial<BuscaDeProcessos>) => {
    setProtocolo(false);
    aoMudar(mudanca);
  };
  const painelAberto = protocolo || busca.novo === 1 || busca.aberto !== undefined;
  return (
    <>
      <Cabecalho
        aoProtocolo={() => setProtocolo(true)}
        aoCadastrar={() => mudar({ novo: 1, aberto: undefined, area: "processos" })}
      />
      <div
        className={cn(
          "grid min-h-0 flex-1 grid-rows-[auto_minmax(0,1fr)] overflow-hidden rounded-lg border bg-card",
          painelAberto && "md:grid-cols-[minmax(22rem,30rem)_1fr]",
        )}
      >
        <div className={cn("border-b px-3 py-1.5", painelAberto && "md:col-span-2")}>
          <FiltrosDeProcessos busca={busca} aoMudar={mudar} />
        </div>
        <div className={cn("min-h-0", painelAberto && "hidden border-r md:block")}>
          <ListaDeProcessos
            filtros={{
              situacao: busca.situacao,
              parado: busca.parado === 1,
              semCliente: busca.semCliente === 1,
              busca: busca.busca,
            }}
            aberto={busca.aberto}
            aoAbrir={(aberto) => mudar({ aberto, novo: undefined })}
          />
        </div>
        <div className={cn("min-h-0", !painelAberto && "hidden")}>
          <Painel
            busca={busca}
            aoMudar={mudar}
            protocolo={protocolo}
            aoFecharProtocolo={() => setProtocolo(false)}
          />
        </div>
      </div>
    </>
  );
}

type PainelProps = Props & { protocolo: boolean; aoFecharProtocolo: () => void };

// número repetido abre o existente (cenário 1); a ficha diz que ele já estava cadastrado
function Painel({ busca, aoMudar, protocolo, aoFecharProtocolo }: PainelProps) {
  const [jaExistia, setJaExistia] = useState<string>();
  const fechar = () => aoMudar({ novo: undefined, aberto: undefined });
  const abrir = (aberto: string, existia: boolean) => {
    setJaExistia(existia ? aberto : undefined);
    aoMudar({ aberto, novo: undefined });
  };
  if (protocolo) return <ProtocoloInteligente aoGravar={abrir} aoCancelar={aoFecharProtocolo} />;
  if (busca.novo === 1) {
    return <CadastroDeProcesso aoCadastrar={abrir} aoCancelar={fechar} />;
  }
  if (busca.aberto === undefined) return <EstadoVazio titulo="Escolha um processo na lista" />;
  return (
    <FichaDoProcesso
      key={busca.aberto}
      id={busca.aberto}
      aviso={
        jaExistia === busca.aberto
          ? "Este número já estava cadastrado: este é o processo."
          : undefined
      }
      aoVoltar={fechar}
    />
  );
}
