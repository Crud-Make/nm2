import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePaginaPublica } from "../api/candidatos";
import { mensagemDoLink } from "../mensagens";
import { FormularioPublico } from "./formulario-publico";

export function PaginaPublica({ token }: { token: string }) {
  const consulta = usePaginaPublica(token);
  const [enviado, setEnviado] = useState(false);
  const [trocar, setTrocar] = useState(false);
  const recebido =
    consulta.data !== undefined && (enviado || (consulta.data.fotoEnviada && !trocar));
  return (
    <Moldura>
      {consulta.isPending ? (
        <Carregando rotulo="Abrindo o link">
          <Esqueleto className="h-64 w-full" />
        </Carregando>
      ) : consulta.isLoadingError ? (
        <EstadoErro
          mensagem={mensagemDoLink(consulta.error)}
          aoTentar={() => void consulta.refetch()}
        />
      ) : recebido ? (
        <Recebido
          aoTrocar={() => {
            setEnviado(false);
            setTrocar(true);
          }}
        />
      ) : (
        <>
          <AvisoDeFalha consulta={consulta} />
          <FormularioPublico
            token={token}
            dados={consulta.data}
            aoEnviado={() => setEnviado(true)}
          />
        </>
      )}
    </Moldura>
  );
}

function Moldura({ children }: { children: ReactNode }) {
  return (
    <div className="grid min-h-svh place-items-center bg-background p-4">
      <div className="w-full max-w-md rounded-xl border bg-card p-6">{children}</div>
    </div>
  );
}

function Recebido({ aoTrocar }: { aoTrocar: () => void }) {
  return (
    <div className="space-y-4 text-center">
      <h1 className="text-2xl font-semibold">Recebido</h1>
      <p className="text-sm text-muted-foreground">
        A foto foi recebida. A equipe entra em contato para marcar a entrevista.
      </p>
      <Button variante="contorno" className="w-full" onClick={aoTrocar}>
        Enviar outra foto
      </Button>
    </div>
  );
}
