import { useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";

import { useApagarPasta, useArquivarPasta, type PastaDaCarteira } from "../api/clientes";
import { Icone } from "./icones";
import { MoverParaPasta } from "./mover-para-pasta";

const ITEM =
  "flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-pairar";

interface PropsDoMenu {
  pasta: PastaDaCarteira;
  aoAbrir: (id: string) => void;
  // só o admin apaga (spec 071, cenário 5; NM ONE ControladoriaPage.tsx:254-273)
  aoApagar: ((p: PastaDaCarteira, deVez: boolean) => void) | undefined;
}

export function MenuDaPasta({ pasta, aoAbrir, aoApagar }: PropsDoMenu) {
  const [aberto, setAberto] = useState(false);
  const escolher = (acao: () => void) => () => {
    setAberto(false);
    acao();
  };
  return (
    <span className="relative" onClick={(e) => e.stopPropagation()}>
      <button
        type="button"
        aria-label={`Ações da pasta de ${pasta.nome}`}
        aria-expanded={aberto}
        onClick={() => setAberto((a) => !a)}
        className="grid size-7 place-items-center rounded-lg text-muted-foreground hover:bg-pairar"
      >
        <Icone nome="menu" />
      </button>
      {aberto && (
        <span className="absolute right-0 z-20 mt-1 block w-52 rounded-lg border bg-card p-1 shadow-lg">
          <button
            type="button"
            onClick={escolher(() => aoAbrir(pasta.id))}
            className={ITEM}
          >
            <Icone nome="pastaAberta" classe="size-3.5" /> Abrir pasta
          </button>
          <MoverParaPasta pasta={pasta} aoFechar={() => setAberto(false)} />
          {aoApagar !== undefined && (
            <>
              <button
                type="button"
                onClick={escolher(() => aoApagar(pasta, false))}
                className={ITEM}
              >
                <Icone nome="pastaAberta" classe="size-3.5" /> Arquivar
              </button>
              <button
                type="button"
                onClick={escolher(() => aoApagar(pasta, true))}
                className={`${ITEM} text-destructive`}
              >
                <Icone nome="lixeira" classe="size-3.5" /> Apagar pasta
              </button>
            </>
          )}
        </span>
      )}
    </span>
  );
}

// arquivar: some da carteira e fica no banco (spec 031, cenário 12); de vez: sai do banco (pedido de 16/12/2026)
export function ConfirmarApagar({
  pasta,
  deVez,
  aoFechar,
}: {
  pasta: PastaDaCarteira;
  deVez: boolean;
  aoFechar: () => void;
}) {
  const arquivarPasta = useArquivarPasta();
  const apagarPasta = useApagarPasta();
  const arquivar = deVez ? apagarPasta : arquivarPasta;
  const apagar = () => arquivar.mutate(pasta.id, { onSuccess: aoFechar });
  const titulo = deVez ? "Apagar pasta" : "Arquivar pasta";
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-apagar-pasta"
        className="w-full max-w-sm space-y-3 rounded-xl border bg-card p-5 shadow-lg"
      >
        <h2
          id="titulo-apagar-pasta"
          className="flex items-center gap-2 font-semibold text-destructive"
        >
          <Icone nome="lixeira" classe="size-5" /> {titulo}
        </h2>
        <p className="text-sm text-muted-foreground">
          <strong className="text-foreground">{pasta.nome}</strong>:{" "}
          {deVez
            ? "Apaga a pasta, os documentos e o histórico. Não dá para desfazer."
            : "a pasta sai da Controladoria; os documentos e processos continuam guardados."}
        </p>
        {arquivar.isError && (
          <p role="alert" className="text-sm text-destructive">
            {deVez && arquivar.error instanceof ErroDaApi && arquivar.error.status === 409
              ? "A pasta tem recebimentos e não pode ser apagada. Arquive."
              : "Não deu certo. Tente de novo."}
          </p>
        )}
        <Botoes
          titulo={titulo}
          aoCancelar={aoFechar}
          aoApagar={apagar}
          pendente={arquivar.isPending}
        />
      </div>
    </div>
  );
}

function Botoes(p: {
  titulo: string;
  aoCancelar: () => void;
  aoApagar: () => void;
  pendente: boolean;
}) {
  return (
    <div className="flex justify-end gap-2 pt-2">
      <Button variante="contorno" onClick={p.aoCancelar}>
        Cancelar
      </Button>
      <Button
        className="bg-destructive text-white hover:bg-destructive/90"
        onClick={p.aoApagar}
        disabled={p.pendente}
      >
        <Icone nome="lixeira" /> {p.titulo}
      </Button>
    </div>
  );
}
