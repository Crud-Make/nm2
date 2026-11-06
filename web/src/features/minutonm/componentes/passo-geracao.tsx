import { useEffect } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useMinuta, useTentarDeNovo, type Minuta } from "../api/minutas";
import { ETAPAS_DA_GERACAO, modoDe, NOMES_DO_MODO } from "../formatacao";
import { TelaDoRoteiro } from "./tela-do-roteiro";

interface Props {
  minutaId: string;
  aoAbrir: (minutaId: string) => void;
  aoPedirOutra: () => void;
}

// mostra a etapa atual; pronta, abre o editor sozinha (o Chat já nasce pronto e abre a conversa)
export function PassoGeracao({ minutaId, aoAbrir, aoPedirOutra }: Props) {
  const consulta = useMinuta(minutaId);
  const pronta = consulta.data?.estado === "pronta";
  useEffect(() => {
    if (pronta) aoAbrir(minutaId);
  }, [pronta, minutaId, aoAbrir]);

  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo a minuta">
        <Esqueleto className="h-10 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível acompanhar a geração."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const minuta = consulta.data;
  if (minuta.estado === "falhou") {
    return <FalhaNaGeracao minuta={minuta} aoPedirOutra={aoPedirOutra} />;
  }
  if (minuta.estado === "aguardando_roteiro") return <TelaDoRoteiro minutaId={minuta.id} />;
  if (minuta.estado === "pronta") return <Abrindo minuta={minuta} />;
  return (
    <p role="status" className="text-sm">
      <span className="font-medium">{minuta.titulo}</span>:{" "}
      {minuta.etapa === undefined ? "Na fila para gerar" : ETAPAS_DA_GERACAO[minuta.etapa]}…
    </p>
  );
}

function Abrindo({ minuta }: { minuta: Minuta }) {
  const modo = modoDe(minuta);
  return (
    <p className="text-sm">
      {modo === "chat" ? "Abrindo a conversa…" : `${NOMES_DO_MODO[modo]} pronta. Abrindo o editor…`}
    </p>
  );
}

function FalhaNaGeracao({ minuta, aoPedirOutra }: { minuta: Minuta; aoPedirOutra: () => void }) {
  const tentar = useTentarDeNovo();
  return (
    <div role="alert" className="space-y-2">
      <p className="text-sm font-medium text-destructive">
        {NOMES_DO_MODO[modoDe(minuta)]} não gerada
      </p>
      {minuta.motivoFalha !== undefined && (
        <p className="text-sm text-destructive">{minuta.motivoFalha}</p>
      )}
      <div className="flex gap-2">
        <Button
          variante="contorno"
          disabled={tentar.isPending}
          onClick={() => tentar.mutate(minuta.id)}
        >
          {tentar.isPending ? "Pedindo…" : "Tentar de novo"}
        </Button>
        <Button variante="fantasma" onClick={aoPedirOutra}>
          Pedir outra minuta
        </Button>
      </div>
    </div>
  );
}
