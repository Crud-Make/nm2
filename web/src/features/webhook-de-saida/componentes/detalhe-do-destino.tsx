import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useAlterarDestino,
  useApagarDestino,
  useTestarDestino,
  useTrocarSegredo,
  type DestinoWebhook,
} from "../api/destinos";
import { Entregas } from "./entregas";
import { EdicaoDeDestino } from "./formulario-de-destino";
import { SegredoNovo } from "./segredo-novo";

export function DetalheDoDestino({ destino }: { destino: DestinoWebhook }) {
  const [editando, setEditando] = useState(false);
  const alterar = useAlterarDestino(destino.id);
  return (
    <div className="mt-4 space-y-6 border-t pt-4">
      {editando ? (
        <EdicaoDeDestino destino={destino} aoFechar={() => setEditando(false)} />
      ) : (
        <div className="flex flex-wrap items-center gap-2">
          <Testar id={destino.id} />
          <Button
            variante="contorno"
            disabled={alterar.isPending}
            onClick={() => alterar.mutate({ ativo: !destino.ativo })}
          >
            {destino.ativo ? "Pausar destino" : "Reativar destino"}
          </Button>
          <Button variante="contorno" onClick={() => setEditando(true)}>
            Editar destino
          </Button>
          {alterar.isError && (
            <span role="alert" className="text-sm text-destructive">
              Não foi possível alterar o destino.
            </span>
          )}
        </div>
      )}
      <TrocaDeSegredo id={destino.id} />
      <Entregas id={destino.id} />
      <Apagar destino={destino} />
    </div>
  );
}

function Testar({ id }: { id: string }) {
  const testar = useTestarDestino(id);
  return (
    <>
      <Button disabled={testar.isPending} onClick={() => testar.mutate()}>
        {testar.isPending ? "Enviando teste" : "Testar destino"}
      </Button>
      {testar.isError && (
        <span role="alert" className="text-sm text-destructive">
          Não foi possível enviar o teste. Tente de novo.
        </span>
      )}
      {testar.data !== undefined && <Resposta {...testar.data} />}
    </>
  );
}

function Resposta(r: { ok: boolean; statusHttp?: number; duracaoMs: number; erro?: string }) {
  const http = r.statusHttp === undefined ? "" : `HTTP ${r.statusHttp}, `;
  return (
    <span role="status" className={`text-sm tabular-nums ${r.ok ? "" : "text-destructive"}`}>
      {r.ok ? "Recebido" : "Falhou"}: {http}
      {r.duracaoMs} ms{r.erro === undefined ? "" : ` (${r.erro})`}
    </span>
  );
}

function TrocaDeSegredo({ id }: { id: string }) {
  const trocar = useTrocarSegredo(id);
  const [confirmando, setConfirmando] = useState(false);
  return (
    <section aria-label="Segredo" className="space-y-2">
      <h3 className="text-sm font-semibold">Segredo</h3>
      {trocar.data === undefined ? (
        <p className="text-sm text-muted-foreground">Definido.</p>
      ) : (
        <SegredoNovo valor={trocar.data} />
      )}
      {confirmando && (
        <p role="alert" className="text-sm text-atencao">
          Por 24 h os envios levam a assinatura antiga e a nova; depois, só a nova.
        </p>
      )}
      <BotoesDoSegredo
        confirmando={confirmando}
        ocupado={trocar.isPending}
        aoPedir={() => {
          setConfirmando(!confirmando);
          if (confirmando) trocar.mutate();
        }}
        aoCancelar={() => setConfirmando(false)}
      />
      {trocar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível trocar o segredo. Tente de novo.
        </p>
      )}
    </section>
  );
}

function Apagar({ destino }: { destino: DestinoWebhook }) {
  const apagar = useApagarDestino(destino.id);
  const [confirmando, setConfirmando] = useState(false);
  if (!confirmando) {
    return (
      <Button variante="fantasma" onClick={() => setConfirmando(true)}>
        Apagar destino
      </Button>
    );
  }
  return (
    <div role="alert" className="space-y-2">
      <p className="text-sm text-destructive">
        Apagar {destino.nome} e o histórico de entregas? Não tem volta.
      </p>
      <div className="flex gap-2">
        <Button disabled={apagar.isPending} onClick={() => apagar.mutate()}>
          Confirmar e apagar
        </Button>
        <Button variante="fantasma" onClick={() => setConfirmando(false)}>
          Cancelar
        </Button>
      </div>
      {apagar.isError && (
        <p className="text-sm text-destructive">Não foi possível apagar. Tente de novo.</p>
      )}
    </div>
  );
}

interface PropsDosBotoes {
  confirmando: boolean;
  ocupado: boolean;
  aoPedir: () => void;
  aoCancelar: () => void;
}

function BotoesDoSegredo(p: PropsDosBotoes) {
  return (
    <div className="flex gap-2">
      <Button variante="contorno" disabled={p.ocupado} onClick={p.aoPedir}>
        {p.confirmando ? "Confirmar troca" : "Trocar segredo"}
      </Button>
      {p.confirmando && (
        <Button variante="fantasma" onClick={p.aoCancelar}>
          Cancelar
        </Button>
      )}
    </div>
  );
}
