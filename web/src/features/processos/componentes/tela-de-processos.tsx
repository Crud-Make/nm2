import { cn } from "cn";
import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { EstadoVazio } from "@/ui/estado";

import { areaEfetiva, type Area, type BuscaDeProcessos } from "../busca";
import { CadastroDeProcesso } from "./cadastro";
import { FichaDoProcesso } from "./ficha";
import { FiltrosDeProcessos } from "./filtros";
import { ListaDeProcessos } from "./lista";
import { PainelDeMovimentacoes } from "./painel-de-movimentacoes";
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
  aoManifestar: (origem: OrigemDaManifestacao) => void;
}) {
  const { busca } = p;
  const aoMudar = (mudanca: Partial<BuscaDeProcessos>) => p.aoNavegar({ ...busca, ...mudanca });
  const area = areaEfetiva(busca);
  const escolher = (proxima: Area) =>
    aoMudar({ area: proxima, aberto: undefined, novo: undefined });
  return (
    <main className="flex h-full flex-col gap-3 p-2 md:p-4">
      <Trilho area={area} aoEscolher={escolher} />
      {area === "painel" && (
        <PainelDeMovimentacoes periodo={busca.periodo ?? "30"} aoNavegar={aoMudar} />
      )}
      {area === "processos" && <AreaDeProcessos busca={busca} aoMudar={aoMudar} />}
      {area === "movimentacoes" && (
        <AbaDeMovimentacoes busca={busca}>{p.movimentacoes}</AbaDeMovimentacoes>
      )}
      {area === "prazos" && <PrazosEAudiencias aoNavegar={aoMudar} aoManifestar={p.aoManifestar} />}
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
      <p className="px-2 text-sm text-muted-foreground">{recorte}</p>
      {children}
    </div>
  );
}

function AreaDeProcessos({ busca, aoMudar }: Props) {
  const painelAberto = busca.novo === 1 || busca.aberto !== undefined;
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-2 px-2">
        <h1 className="text-lg font-semibold">Processos</h1>
        <Button onClick={() => aoMudar({ novo: 1, aberto: undefined, area: "processos" })}>
          Cadastrar processo
        </Button>
      </div>
      <FiltrosDeProcessos busca={busca} aoMudar={aoMudar} />
      <div className="grid min-h-0 flex-1 overflow-hidden rounded-xl border bg-card md:grid-cols-[minmax(22rem,30rem)_1fr]">
        <div className={cn("min-h-0 border-r", painelAberto && "hidden md:block")}>
          <ListaDeProcessos
            filtros={{
              situacao: busca.situacao,
              parado: busca.parado === 1,
              semCliente: busca.semCliente === 1,
              busca: busca.busca,
            }}
            aberto={busca.aberto}
            aoAbrir={(aberto) => aoMudar({ aberto, novo: undefined })}
          />
        </div>
        <div className={cn("min-h-0", !painelAberto && "hidden md:block")}>
          <Painel busca={busca} aoMudar={aoMudar} />
        </div>
      </div>
    </>
  );
}

// número repetido abre o existente (cenário 1); a ficha diz que ele já estava cadastrado
function Painel({ busca, aoMudar }: Props) {
  const [jaExistia, setJaExistia] = useState<string>();
  const fechar = () => aoMudar({ novo: undefined, aberto: undefined });
  if (busca.novo === 1) {
    return (
      <CadastroDeProcesso
        aoCadastrar={(aberto, existia) => {
          setJaExistia(existia ? aberto : undefined);
          aoMudar({ aberto, novo: undefined });
        }}
        aoCancelar={fechar}
      />
    );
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
