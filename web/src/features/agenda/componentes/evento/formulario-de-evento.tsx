import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { type Tarefa, useApagarEvento, useCriarEvento, useEditarEvento } from "../../api/evento";
import { type CampoComErro, CamposDoEvento, type Valores } from "./campos-do-evento";
import { Janela } from "./janela";

interface Props {
  aberto: boolean;
  aoFechar: () => void;
  evento?: Tarefa;
  inicioSugerido?: Date;
}

const doisDigitos = (n: number) => String(n).padStart(2, "0");
const dataLocal = (d: Date) =>
  `${d.getFullYear()}-${doisDigitos(d.getMonth() + 1)}-${doisDigitos(d.getDate())}`;
const horaLocal = (d: Date) => `${doisDigitos(d.getHours())}:${doisDigitos(d.getMinutes())}`;

function iniciais(evento?: Tarefa, sugerido?: Date): Valores {
  const inicio = evento?.inicio === undefined ? sugerido : new Date(evento.inicio);
  return {
    tipo: evento?.tipo ?? "tarefa",
    responsavelId: evento?.responsavel?.id ?? "",
    contatoId: evento?.contatoId ?? "",
    titulo: evento?.descricao ?? "",
    data: inicio === undefined ? "" : dataLocal(inicio),
    hora: inicio === undefined ? "09:00" : horaLocal(inicio),
    duracaoMin: evento?.duracaoMin ?? 30,
    linkReuniao: evento?.linkReuniao ?? "",
  };
}

// o pai monta de novo a cada abertura: estado e chave de idempotência nascem aqui
export function FormularioDeEvento(p: Props) {
  if (!p.aberto) return null;
  return <Aberto {...p} />;
}

function Aberto({ aoFechar, evento, inicioSugerido }: Props) {
  const [v, setV] = useState(() => iniciais(evento, inicioSugerido));
  const [erro, setErro] = useState<CampoComErro>();
  const [confirmando, setConfirmando] = useState(false);
  const [chave] = useState(() => crypto.randomUUID());
  const criar = useCriarEvento(chave);
  const editar = useEditarEvento(evento?.id ?? "");
  const apagar = useApagarEvento(evento?.id ?? "");
  const salvar = evento === undefined ? criar : editar;

  const enviar = (e: React.FormEvent) => {
    e.preventDefault();
    const falta: CampoComErro | undefined =
      v.titulo.trim() === "" ? "titulo" : v.data === "" ? "data" : undefined;
    setErro(falta);
    if (falta !== undefined) return document.getElementById(`ev-${falta}`)?.focus();
    const comum = {
      descricao: v.titulo.trim(),
      tipo: v.tipo,
      inicio: new Date(`${v.data}T${v.hora || "00:00"}`).toISOString(),
      duracaoMin: v.duracaoMin,
    };
    const opcoes = { onSuccess: aoFechar };
    if (evento === undefined) {
      criar.mutate(
        {
          ...comum,
          responsavelId: v.responsavelId || undefined,
          contatoId: v.contatoId || undefined,
          linkReuniao: v.linkReuniao || undefined,
        },
        opcoes,
      );
    } else {
      editar.mutate(
        {
          ...comum,
          responsavelId: v.responsavelId || null,
          contatoId: v.contatoId || null,
          linkReuniao: v.linkReuniao || null,
        },
        opcoes,
      );
    }
  };

  return (
    <Janela titulo={evento === undefined ? "Novo evento" : "Editar evento"} aoFechar={aoFechar}>
      <form noValidate onSubmit={enviar} className="flex flex-col gap-4">
        <CamposDoEvento v={v} erro={erro} mudar={(m) => setV((atual) => ({ ...atual, ...m }))} />
        {salvar.isError && (
          <p role="alert" className="text-sm text-destructive">
            {ehStatus(salvar.error, 422) || ehStatus(salvar.error, 400)
              ? "Confira o título e a data: o servidor recusou o evento."
              : "Não foi possível salvar. Tente de novo."}
          </p>
        )}
        {apagar.isError && (
          <p role="alert" className="text-sm text-destructive">
            Não foi possível excluir. Tente de novo.
          </p>
        )}
        <footer className="flex items-center justify-between gap-2">
          {evento !== undefined && !confirmando && (
            <Button variante="fantasma" onClick={() => setConfirmando(true)}>
              Excluir
            </Button>
          )}
          {confirmando && (
            <div className="flex items-center gap-2 text-sm">
              <span>Excluir este evento?</span>
              <Button variante="contorno" onClick={() => setConfirmando(false)}>
                Não
              </Button>
              <Button
                disabled={apagar.isPending}
                onClick={() => apagar.mutate(undefined, { onSuccess: aoFechar })}
              >
                Sim, excluir
              </Button>
            </div>
          )}
          <Button type="submit" className="ml-auto" disabled={salvar.isPending}>
            {salvar.isPending ? "Salvando…" : "Salvar"}
          </Button>
        </footer>
      </form>
    </Janela>
  );
}
