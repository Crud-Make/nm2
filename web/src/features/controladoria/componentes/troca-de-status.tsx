import { cn } from "cn";
import { useCallback, useEffect, useState } from "react";

import type { Status } from "../estilos";
import { estiloDoStatus, STATUS } from "../estilos";
import { useEditarPasta } from "../api/pasta";
import { Icone } from "./icones";

interface Props {
  id: string;
  nome: string;
  status: string;
  grande?: boolean;
}

// 6 status em 5 grupos com título, na ordem do NM ONE (status-cliente.ts:32-40, StatusDot.tsx:94-115)
const GRUPOS: { titulo: string; itens: Status[] }[] = [
  { titulo: "Falta documento", itens: ["falta_documento"] },
  { titulo: "Em andamento", itens: ["em_andamento", "pronto_para_protocolo"] },
  { titulo: "Protocolado", itens: ["feito_protocolo"] },
  { titulo: "Concluído", itens: ["concluido"] },
  { titulo: "Só acompanhar", itens: ["acompanhar"] },
];

const TEMPO_DO_AVISO = 6000;

// a bolinha diz onde a pasta está e um clique troca, na lista ou na pasta; a troca avisa com
// "Desfazer", que volta ao status anterior (spec 071, cenário 6; StatusDot.tsx:35-52)
function useTrocaComDesfazer(id: string, status: string) {
  const [troca, setTroca] = useState<{ anterior: string; novo: Status }>();
  const fecharAviso = useCallback(() => setTroca(undefined), []);
  const editar = useEditarPasta();
  const trocar = (novo: Status) => {
    if (novo === status) return;
    const anterior = status;
    editar.mutate(
      { id, campos: { status: novo } },
      { onSuccess: () => setTroca({ anterior, novo }) },
    );
  };
  const desfazer = () => {
    const volta = statusValido(troca?.anterior);
    setTroca(undefined);
    if (volta !== undefined) editar.mutate({ id, campos: { status: volta } });
  };
  return { editar, troca, trocar, desfazer, fecharAviso };
}

export function TrocaDeStatus({ id, nome, status, grande = false }: Props) {
  const [aberto, setAberto] = useState(false);
  const { editar, troca, trocar, desfazer, fecharAviso } = useTrocaComDesfazer(
    id,
    status,
  );
  const escolher = (novo: Status) => (setAberto(false), trocar(novo));
  return (
    <span className="relative shrink-0" onClick={(e) => e.stopPropagation()}>
      <Bolinha
        nome={nome}
        status={status}
        grande={grande}
        aberto={aberto}
        ocupado={editar.isPending}
        aoClicar={() => setAberto((a) => !a)}
      />
      {editar.isError && (
        <span
          role="alert"
          className="absolute top-full left-0 mt-0.5 text-[11px] whitespace-nowrap text-destructive"
        >
          Status não salvou
        </span>
      )}
      {aberto && (
        <MenuDeStatus nome={nome} atual={status} aoEscolher={escolher} />
      )}
      {troca !== undefined && (
        <AvisoDeTroca
          texto={`${nome}: ${STATUS[troca.novo].rotulo}`}
          pendente={editar.isPending}
          aoDesfazer={desfazer}
          aoFechar={fecharAviso}
        />
      )}
    </span>
  );
}

interface PropsDaBolinha {
  nome: string;
  status: string;
  grande: boolean;
  aberto: boolean;
  ocupado: boolean;
  aoClicar: () => void;
}

function Bolinha({
  nome,
  status,
  grande,
  aberto,
  ocupado,
  aoClicar,
}: PropsDaBolinha) {
  const estilo = estiloDoStatus(status);
  return (
    <button
      type="button"
      title={estilo.rotulo}
      aria-label={`Status de ${nome}: ${estilo.rotulo}. Trocar status`}
      aria-expanded={aberto}
      disabled={ocupado}
      onClick={aoClicar}
      className={cn(
        "grid place-items-center rounded-full disabled:opacity-60",
        grande ? cn("size-10", estilo.disco) : "size-7 hover:bg-card",
      )}
    >
      {grande ? (
        <Icone nome={estilo.icone} classe="size-5" />
      ) : (
        // na lista densa, disco de 18 px dentro da área de clique de 28 px (spec 098)
        <span
          className={cn(
            "grid size-[18px] place-items-center rounded-full",
            estilo.disco,
          )}
        >
          <Icone nome={estilo.icone} classe="size-2.5" />
        </span>
      )}
    </button>
  );
}

function statusValido(s: string | undefined): Status | undefined {
  return GRUPOS.flatMap((g) => g.itens).find((st) => st === s);
}

interface PropsDoMenu {
  nome: string;
  atual: string;
  aoEscolher: (s: Status) => void;
}

function MenuDeStatus({ nome, atual, aoEscolher }: PropsDoMenu) {
  return (
    <span className="absolute left-0 z-20 mt-1 block w-60 rounded-lg border bg-card p-1 shadow-lg">
      <span className="block truncate px-2 py-1 text-[11px] text-muted-foreground">
        {nome}
      </span>
      {GRUPOS.map((g) => (
        <span
          key={g.titulo}
          role="group"
          aria-label={g.titulo}
          className="block border-t pt-1"
        >
          <span className="block px-2 py-1 text-[10px] font-semibold tracking-wide text-muted-foreground uppercase">
            {g.titulo}
          </span>
          {g.itens.map((s) => (
            <button
              key={s}
              type="button"
              onClick={() => aoEscolher(s)}
              className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-pairar"
            >
              <span
                className={cn(
                  "grid size-5 place-items-center rounded-full",
                  STATUS[s].disco,
                )}
              >
                <Icone nome={STATUS[s].icone} classe="size-3" />
              </span>
              <span className="flex-1">{STATUS[s].rotulo}</span>
              {s === atual && (
                <Icone nome="ok" classe="size-3.5 text-primary" />
              )}
            </button>
          ))}
        </span>
      ))}
    </span>
  );
}

interface PropsDoAviso {
  texto: string;
  pendente: boolean;
  aoDesfazer: () => void;
  aoFechar: () => void;
}

function AvisoDeTroca({ texto, pendente, aoDesfazer, aoFechar }: PropsDoAviso) {
  useEffect(() => {
    const relogio = setTimeout(aoFechar, TEMPO_DO_AVISO);
    return () => clearTimeout(relogio);
  }, [aoFechar]);
  return (
    <span
      role="status"
      className="fixed bottom-4 left-1/2 z-30 flex -translate-x-1/2 items-center gap-3 rounded-lg border bg-card px-3 py-2 text-sm shadow-flutuante"
    >
      <span>{texto}</span>
      <button
        type="button"
        disabled={pendente}
        onClick={aoDesfazer}
        className="font-medium text-canal-acento disabled:opacity-60"
      >
        Desfazer
      </button>
      <button
        type="button"
        onClick={aoFechar}
        className="text-muted-foreground"
      >
        Fechar
      </button>
    </span>
  );
}
