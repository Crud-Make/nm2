import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoVazio } from "@/ui/estado";

import type { BuscaDeProcessos } from "../busca";
import { CadastroDeProcesso } from "./cadastro";
import { FichaDoProcesso } from "./ficha";
import { FiltrosDeProcessos } from "./filtros";
import { ListaDeProcessos } from "./lista";

interface Props {
  busca: BuscaDeProcessos;
  aoMudar: (mudanca: Partial<BuscaDeProcessos>) => void;
}

export function TelaDeProcessos(p: {
  busca: BuscaDeProcessos;
  aoNavegar: (busca: BuscaDeProcessos) => void;
}) {
  const { busca } = p;
  const aoMudar = (mudanca: Partial<BuscaDeProcessos>) => p.aoNavegar({ ...busca, ...mudanca });
  const painelAberto = busca.novo === 1 || busca.aberto !== undefined;
  return (
    <main className="flex h-full flex-col gap-3 p-2 md:p-4">
      <div className="flex flex-wrap items-center justify-between gap-2 px-2">
        <h1 className="text-lg font-semibold">Processos</h1>
        <Button onClick={() => aoMudar({ novo: 1, aberto: undefined })}>Cadastrar processo</Button>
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
    </main>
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
