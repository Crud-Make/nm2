import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useTestemunhas } from "../api/testemunhas";
import { CartaoDaTestemunha } from "./cartao-da-testemunha";
import { Icone } from "./icones";
import { NovaTestemunha } from "./nova-testemunha";

function Lista({ audienciaId }: { audienciaId: string }) {
  const testemunhas = useTestemunhas(audienciaId);
  if (testemunhas.isPending) {
    return (
      <Carregando rotulo="Carregando testemunhas">
        <Esqueleto className="h-14 w-full" />
      </Carregando>
    );
  }
  if (testemunhas.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as testemunhas. Tente de novo."
        aoTentar={() => void testemunhas.refetch()}
      />
    );
  }
  if (testemunhas.data.length === 0) {
    return (
      <div className="rounded-lg border border-dashed">
        <EstadoVazio titulo="Nenhuma testemunha cadastrada">
          Cadastre as testemunhas desta audiência para organizar contatos, orientação e o rol.
        </EstadoVazio>
      </div>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={testemunhas} />
      <ul className="space-y-2">
        {testemunhas.data.map((t) => (
          <CartaoDaTestemunha key={t.id} t={t} audienciaId={audienciaId} />
        ))}
      </ul>
    </>
  );
}

function Contagem({ audienciaId }: { audienciaId: string }) {
  const testemunhas = useTestemunhas(audienciaId);
  const itens = testemunhas.data ?? [];
  const confirmadas = itens.filter((t) => t.status === "confirmada").length;
  return (
    <span className="text-sm font-medium">
      Testemunhas: {confirmadas}/{itens.length} confirmadas
    </span>
  );
}

export function Testemunhas({ audienciaId }: { audienciaId: string }) {
  const [nova, setNova] = useState(false);
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Contagem audienciaId={audienciaId} />
        <Button className="h-8 text-xs" onClick={() => setNova(true)}>
          <Icone nome="mais" className="h-3.5 w-3.5" /> Nova Testemunha
        </Button>
      </div>
      <Lista audienciaId={audienciaId} />
      {nova && <NovaTestemunha audienciaId={audienciaId} aoFechar={() => setNova(false)} />}
    </div>
  );
}
