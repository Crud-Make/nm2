import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConectarEvolution, useDesconectarEvolution, useEvolution } from "../api/conexoes";
import { COLUNAS } from "./cartao";

const TITULO = "WhatsApp (QR code)";

// linha do WhatsApp não oficial (Evolution), logo abaixo do WhatsApp oficial
export function WhatsappQr() {
  return (
    <section aria-label={TITULO} className="py-4">
      <div className={COLUNAS}>
        <h2 className="font-semibold">{TITULO}</h2>
        <p className="text-sm text-atencao md:col-span-4">
          Conexão não oficial: a Meta pode bloquear o número.
        </p>
      </div>
      <div className="mt-3">
        <Conteudo />
      </div>
    </section>
  );
}

function Conteudo() {
  const consulta = useEvolution();
  const conectar = useConectarEvolution();
  const desconectar = useDesconectarEvolution();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo o WhatsApp (QR code)">
        <Esqueleto className="h-9 w-40" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler o WhatsApp (QR code)."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (conectar.isError || desconectar.isError) {
    return (
      <EstadoErro
        mensagem={
          conectar.isError ? "Não foi possível gerar o QR code." : "Não foi possível desconectar."
        }
        aoTentar={() => (conectar.isError ? conectar.mutate() : desconectar.mutate())}
      />
    );
  }
  const { estado, numero, qrcode } = consulta.data;
  if (estado === "conectado") {
    return <Conectado numero={numero} desconectar={desconectar} />;
  }
  if (estado === "pareando" && qrcode !== undefined) return <Qr qrCode={qrcode} />;
  return (
    <Button disabled={conectar.isPending} onClick={() => conectar.mutate()}>
      {conectar.isPending
        ? "Gerando QR code…"
        : estado === "desconectado"
          ? "Reconectar"
          : "Conectar"}
    </Button>
  );
}

function Conectado(props: {
  numero?: string;
  desconectar: ReturnType<typeof useDesconectarEvolution>;
}) {
  const { numero, desconectar } = props;
  return (
    <div className="flex flex-wrap items-center gap-3">
      <p role="status" className="text-sm tabular-nums">
        Conectado{numero ? ` (${numero})` : ""}.
      </p>
      <Button
        variante="contorno"
        disabled={desconectar.isPending}
        onClick={() => {
          if (window.confirm("Desconectar o WhatsApp (QR code)?")) desconectar.mutate();
        }}
      >
        Desconectar
      </Button>
    </div>
  );
}

function Qr({ qrCode }: { qrCode: string }) {
  return (
    <div className="space-y-2" aria-live="polite">
      <p className="text-sm">No celular, abra o WhatsApp, Aparelhos conectados, e leia o código:</p>
      <img src={qrCode} alt="QR code do WhatsApp" className="size-56" />
      <p className="text-xs text-muted-foreground">Aguardando a leitura…</p>
    </div>
  );
}
