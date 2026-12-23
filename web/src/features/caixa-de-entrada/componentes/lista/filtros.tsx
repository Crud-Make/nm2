import { cn } from "cn";
import { useEffect, useState } from "react";

import type { Canal } from "@/api/tipos";

import { Input } from "@/ui/input";

import {
  type FiltrosDaCaixa,
  haFiltro,
  SEM_FILTROS,
  termoDeBusca,
  type TipoDeContato,
} from "../../busca";
import { FiltroDeAgente } from "./filtro-de-agente";
import { FiltroDeEtiquetas } from "./filtro-de-etiquetas";
import { FiltroDeNumero } from "./filtro-de-numero";

const canais: { valor: Canal | undefined; rotulo: string }[] = [
  { valor: undefined, rotulo: "Todos" },
  { valor: "whatsapp", rotulo: "WhatsApp" },
  { valor: "instagram", rotulo: "Instagram" },
];

const tipos: { valor: TipoDeContato | undefined; rotulo: string }[] = [
  { valor: "lead", rotulo: "Leads" },
  { valor: "cliente", rotulo: "Clientes" },
  { valor: undefined, rotulo: "Todos" },
];

function estiloDoChip(ativo: boolean): string {
  return cn(
    "h-6 pressionar rounded-full px-2 text-xs focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
    ativo
      ? "bg-canal-acento-suave font-semibold text-canal-acento-texto"
      : "font-medium text-muted-foreground ring-1 ring-border ring-inset hover:bg-pairar hover:text-foreground",
  );
}

interface Props {
  filtros: FiltrosDaCaixa;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
}

export const ESPERA_DA_BUSCA = 300;

// o texto digitado é local; só o termo com 2+ letras, depois de 300 ms parado, vai para a URL
function CampoDeBusca({ filtros, aoMudar }: Props) {
  const [texto, setTexto] = useState(filtros.busca ?? "");
  const termo = termoDeBusca(texto);
  useEffect(() => {
    if (termo === filtros.busca) return;
    const espera = setTimeout(
      () => aoMudar({ busca: termo, conversa: undefined }),
      ESPERA_DA_BUSCA,
    );
    return () => clearTimeout(espera);
  }, [termo, filtros.busca, aoMudar]);
  // "Limpar filtros" apaga o termo da URL; o campo acompanha (ajuste durante a renderização)
  const [vistaNaUrl, setVistaNaUrl] = useState(filtros.busca);
  if (vistaNaUrl !== filtros.busca) {
    setVistaNaUrl(filtros.busca);
    if (filtros.busca === undefined && termo !== undefined) setTexto("");
  }
  return (
    <Input
      type="search"
      aria-label="Buscar conversas"
      placeholder="Buscar por nome, telefone ou mensagem"
      maxLength={80}
      className="h-8 text-[13px]"
      value={texto}
      onChange={(e) => setTexto(e.target.value)}
    />
  );
}

// lead ou cliente e "Paradas" valem em qualquer aba e combinam entre si (spec 015, itens 4 e 10)
function FiltrosDeContato({ filtros, aoMudar }: Props) {
  const soParadas = filtros.parada === 1;
  return (
    <div className="contents">
      <div role="group" aria-label="Lead ou cliente" className="flex gap-1">
        {tipos.map(({ valor, rotulo }) => (
          <button
            key={rotulo}
            type="button"
            aria-pressed={filtros.tipo === valor}
            className={estiloDoChip(filtros.tipo === valor)}
            onClick={() => aoMudar({ tipo: valor, conversa: undefined })}
          >
            {rotulo}
          </button>
        ))}
      </div>
      <div className="flex gap-1">
        <FiltroDeConsulta filtros={filtros} aoMudar={aoMudar} />
        <button
          type="button"
          aria-pressed={soParadas}
          className={estiloDoChip(soParadas)}
          onClick={() =>
            aoMudar({ parada: soParadas ? undefined : 1, conversa: undefined })
          }
        >
          Paradas
        </button>
      </div>
    </div>
  );
}

// só as conversas em que o atendimento automático espera a equipe responder (spec 021, cenário 12)
function FiltroDeConsulta({ filtros, aoMudar }: Props) {
  const ligado = filtros.comConsulta === 1;
  return (
    <button
      type="button"
      aria-pressed={ligado}
      className={estiloDoChip(ligado)}
      onClick={() =>
        aoMudar({ comConsulta: ligado ? undefined : 1, conversa: undefined })
      }
    >
      Com consulta aberta
    </button>
  );
}

function FiltroDeCanal({ filtros, aoMudar }: Props) {
  return (
    <div role="group" aria-label="Canal" className="flex gap-1">
      {canais.map(({ valor, rotulo }) => (
        <button
          key={rotulo}
          type="button"
          aria-pressed={filtros.canal === valor}
          className={estiloDoChip(filtros.canal === valor)}
          onClick={() => aoMudar({ canal: valor, conversa: undefined })}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}

export function Filtros({ filtros, aoMudar }: Props) {
  // o campo remonta ao limpar: some até o texto que ainda não tinha ido para a URL (spec 012, item 16)
  const [limpezas, setLimpezas] = useState(0);
  function limpar() {
    setLimpezas((n) => n + 1);
    aoMudar({ ...SEM_FILTROS, conversa: undefined });
  }
  return (
    <div className="space-y-1.5">
      <CampoDeBusca key={limpezas} filtros={filtros} aoMudar={aoMudar} />
      <div className="flex flex-wrap items-center gap-1">
        <LinhaDeFiltros filtros={filtros} aoMudar={aoMudar} aoLimpar={limpar} />
        <FiltrosDeContato filtros={filtros} aoMudar={aoMudar} />
      </div>
    </div>
  );
}

function LinhaDeFiltros({
  filtros,
  aoMudar,
  aoLimpar,
}: Props & { aoLimpar: () => void }) {
  const soNaoLidas = filtros.naoLidas === 1;
  return (
    <div className="contents">
      <FiltroDeCanal filtros={filtros} aoMudar={aoMudar} />
      <button
        type="button"
        aria-pressed={soNaoLidas}
        className={estiloDoChip(soNaoLidas)}
        onClick={() => aoMudar({ naoLidas: soNaoLidas ? undefined : 1 })}
      >
        Só não lidas
      </button>
      <Chip
        ligado={filtros.favoritas === 1}
        aoMudar={(v) => aoMudar({ favoritas: v })}
      >
        Favoritas
      </Chip>
      <Chip
        ligado={filtros.esperando === 1}
        aoMudar={(v) => aoMudar({ esperando: v })}
      >
        Esperando
      </Chip>
      <Chip
        ligado={filtros.arquivadas === 1}
        aoMudar={(v) => aoMudar({ arquivadas: v })}
      >
        Arquivadas
      </Chip>
      <FiltroDeNumero
        filtros={filtros}
        aoMudar={aoMudar}
        classe={cn(
          estiloDoChip(filtros.numero !== undefined),
          "max-w-36 bg-transparent",
        )}
      />
      <FiltroDeEtiquetas
        filtros={filtros}
        aoMudar={aoMudar}
        classe={estiloDoChip(filtros.etiquetas !== undefined)}
      />
      <FiltroDeAgente
        filtros={filtros}
        aoMudar={aoMudar}
        classe={cn(
          estiloDoChip(filtros.agente !== undefined),
          "max-w-36 bg-transparent",
        )}
      />
      {haFiltro(filtros) && (
        <button
          type="button"
          onClick={aoLimpar}
          className="h-6 rounded-md px-1.5 text-xs font-medium text-canal-acento-texto hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          Limpar filtros
        </button>
      )}
    </div>
  );
}

function Chip({
  ligado,
  aoMudar,
  children,
}: {
  ligado: boolean;
  aoMudar: (valor: 1 | undefined) => void;
  children: string;
}) {
  return (
    <button
      type="button"
      aria-pressed={ligado}
      className={estiloDoChip(ligado)}
      onClick={() => aoMudar(ligado ? undefined : 1)}
    >
      {children}
    </button>
  );
}
