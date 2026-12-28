import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Esqueleto } from "@/ui/estado";
import { textoSobre } from "@/ui/formulario";

import {
  falhaDe,
  opcoesDoFormulario,
  type Falha,
  type FormularioPublico,
  type Recebido,
} from "../api/formulario";
import { Preenchimento } from "./preenchimento";

// pública, sem login, aberta quase sempre no celular: uma página só, alvo de toque grande
// o fundo segue o tema do formulário; o rodapé da marca sai com escondeMarca
export function PaginaDoFormulario({ token }: { token: string }) {
  const formulario = useQuery(opcoesDoFormulario(token));
  const fundo = formulario.data?.tema?.corFundo;
  return (
    <main
      className="flex min-h-dvh flex-col items-center gap-4 bg-background px-4 py-6 text-foreground sm:py-10"
      style={fundo === undefined ? undefined : { backgroundColor: fundo }}
    >
      <div className="w-full max-w-xl rounded-xl border border-border bg-card p-5 sm:p-8">
        <Conteudo token={token} formulario={formulario} />
      </div>
      {formulario.data !== undefined && formulario.data.escondeMarca !== true && (
        <p
          className="text-xs text-muted-foreground"
          style={fundo === undefined ? undefined : { color: textoSobre(fundo) }}
        >
          Feito com NM
        </p>
      )}
    </main>
  );
}

interface ConteudoProps {
  token: string;
  formulario: UseQueryResult<FormularioPublico>;
}

function redirecionar(para: string | null | undefined) {
  if (para?.startsWith("https://")) window.location.assign(para);
}

function Conteudo({ token, formulario }: ConteudoProps) {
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
  if (formulario.isLoadingError) return <Indisponivel falha={falhaDe(formulario.error)} />;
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
    <>
      <AvisoDeFalha consulta={formulario} />
      <Preenchimento
        key={rodada}
        token={token}
        formulario={formulario.data}
        aoEnviar={(r) => {
          redirecionar(r.redirecionarPara);
          setRecebido(r);
        }}
      />
    </>
  );
}

const TEXTO_DA_FALHA: Record<Falha, string> = {
  indisponivel: "Formulário indisponível",
  muitos: "Muitos envios, tente mais tarde",
  grande: "Os arquivos passam de 10 MB juntos. Envie arquivos menores.",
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
