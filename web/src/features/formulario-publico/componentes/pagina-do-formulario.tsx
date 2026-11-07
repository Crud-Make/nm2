import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Button } from "@/ui/button";
import { Esqueleto } from "@/ui/estado";

import { falhaDe, opcoesDoFormulario, type Falha, type Recebido } from "../api/formulario";
import { Preenchimento } from "./preenchimento";

// pública, sem login, aberta quase sempre no celular: uma página só, alvo de toque grande
export function PaginaDoFormulario({ token }: { token: string }) {
  return (
    <main className="flex min-h-dvh flex-col items-center bg-background px-4 py-6 text-foreground sm:py-10">
      <div className="w-full max-w-xl rounded-xl border border-border bg-card p-5 sm:p-8">
        <Conteudo token={token} />
      </div>
    </main>
  );
}

function Conteudo({ token }: { token: string }) {
  const formulario = useQuery(opcoesDoFormulario(token));
  const [recebido, setRecebido] = useState<Recebido>();
  // cada envio novo remonta o preenchimento vazio
  const [rodada, setRodada] = useState(0);
  if (formulario.isPending) {
    return (
      <div role="status" aria-label="Abrindo o formulário" className="flex flex-col gap-3">
        <Esqueleto className="h-7 w-2/3" />
        <Esqueleto className="h-11 w-full" />
        <Esqueleto className="h-28 w-full" />
      </div>
    );
  }
  if (formulario.isError) return <Indisponivel falha={falhaDe(formulario.error)} />;
  if (recebido !== undefined) {
    return (
      <Enviado
        recebido={recebido}
        aoReenviar={() => {
          setRecebido(undefined);
          setRodada((n) => n + 1);
        }}
      />
    );
  }
  return (
    <Preenchimento
      key={rodada}
      token={token}
      formulario={formulario.data}
      aoEnviar={(r) => {
        if (r.redirecionarPara?.startsWith("https://")) {
          window.location.assign(r.redirecionarPara);
        }
        setRecebido(r);
      }}
    />
  );
}

const TEXTO_DA_FALHA: Record<Falha, string> = {
  indisponivel: "Formulário indisponível",
  muitos: "Muitos envios, tente mais tarde",
  falha: "Não foi possível abrir o formulário. Confira a conexão e tente de novo.",
};

function Indisponivel({ falha }: { falha: Falha }) {
  return (
    <div role="alert" className="flex flex-col gap-2 py-6 text-center">
      <h1 className="text-lg font-semibold">{TEXTO_DA_FALHA[falha]}</h1>
      {falha === "indisponivel" && (
        <p className="text-sm text-muted-foreground">
          O link pode ter sido trocado ou o formulário fechado. Peça o link novo a quem enviou.
        </p>
      )}
    </div>
  );
}

function Enviado({ recebido, aoReenviar }: { recebido: Recebido; aoReenviar: () => void }) {
  if (recebido.redirecionarPara?.startsWith("https://")) {
    return (
      <p role="status" className="py-6 text-center text-sm text-muted-foreground">
        Resposta enviada. Abrindo a próxima página…
      </p>
    );
  }
  return (
    <div role="status" className="flex flex-col items-center gap-4 py-6 text-center">
      <p className="text-base whitespace-pre-line">{recebido.mensagemFinal}</p>
      {recebido.permitirReenviar && (
        <Button variante="contorno" className="h-11" onClick={aoReenviar}>
          Enviar outra resposta
        </Button>
      )}
    </div>
  );
}
