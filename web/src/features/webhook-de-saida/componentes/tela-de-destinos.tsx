import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useDestinos, type DestinoWebhook } from "../api/destinos";
import { dataEHora, EVENTOS } from "../rotulos";
import { DetalheDoDestino } from "./detalhe-do-destino";
import { FormularioDeDestino } from "./formulario-de-destino";
import { ExemploDeAssinatura } from "./exemplo-de-assinatura";

const PONTO = "size-2 rounded-full"; // unslop-ignore: ponto de situação é círculo por definição

const COLUNAS =
  "grid gap-x-6 gap-y-1 md:grid-cols-[minmax(0,1fr)_10rem_11rem_8rem] md:items-center";

export function TelaDeDestinos() {
  const consulta = useDestinos();
  const [criando, setCriando] = useState(false);
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="font-semibold">Destinos</h2>
        {!criando && <Button onClick={() => setCriando(true)}>Novo destino</Button>}
      </div>
      {criando && <FormularioDeDestino aoFechar={() => setCriando(false)} />}
      <AvisoDeFalha consulta={consulta} />
      {consulta.isPending ? (
        <Carregando rotulo="Lendo os destinos">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      ) : consulta.isLoadingError ? (
        <EstadoErro
          mensagem="Não foi possível ler os destinos."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhum destino cadastrado">
          Cadastre o endereço do sistema do escritório para ele receber os leads sozinho.
        </EstadoVazio>
      ) : (
        <Lista destinos={consulta.data} />
      )}
      <ExemploDeAssinatura />
    </div>
  );
}

function Situacao({ destino }: { destino: DestinoWebhook }) {
  return (
    <div className="text-sm">
      <p className="flex items-center gap-2">
        <span
          aria-hidden
          className={`${PONTO} ${destino.ativo ? "bg-canal-acento" : "bg-atencao"}`}
        />
        {destino.ativo ? "Ativo" : "Pausado"}
      </p>
      {!destino.ativo && destino.pausadoMotivo !== undefined && (
        <p className="text-atencao">{destino.pausadoMotivo}</p>
      )}
    </div>
  );
}

interface PropsDaLinha {
  destino: DestinoWebhook;
  aberta: boolean;
  aoAlternar: () => void;
}

function Linha({ destino, aberta, aoAlternar }: PropsDaLinha) {
  return (
    <li className="py-3">
      <div className={COLUNAS}>
        <div className="min-w-0">
          <p className="truncate font-medium">{destino.nome}</p>
          <p className="truncate font-mono text-xs text-muted-foreground">{destino.url}</p>
          <p className="text-xs text-muted-foreground">
            {destino.eventos.map((e) => EVENTOS[e]).join(", ")}
          </p>
        </div>
        <Situacao destino={destino} />
        <p className="text-sm text-muted-foreground tabular-nums">
          {destino.ultimaEntregaEm === undefined ? "—" : dataEHora(destino.ultimaEntregaEm)}
        </p>
        <div className="md:justify-self-end">
          <Button
            variante="contorno"
            aria-expanded={aberta}
            aria-label={`${aberta ? "Fechar" : "Abrir"} ${destino.nome}`}
            onClick={aoAlternar}
          >
            {aberta ? "Fechar" : "Abrir"}
          </Button>
        </div>
      </div>
      {aberta && <DetalheDoDestino destino={destino} />}
    </li>
  );
}

function Lista({ destinos }: { destinos: DestinoWebhook[] }) {
  const [aberta, setAberta] = useState<string>();
  // pausado exige atenção: vem primeiro
  const ordenados = [...destinos].sort((a, b) => Number(a.ativo) - Number(b.ativo));
  return (
    <ul className="divide-y border-y">
      {ordenados.map((d) => (
        <Linha
          key={d.id}
          destino={d}
          aberta={aberta === d.id}
          aoAlternar={() => setAberta(aberta === d.id ? undefined : d.id)}
        />
      ))}
    </ul>
  );
}
