import { Button } from "@/ui/button";

import { useConectarGmail, useDesconectarGmail, useGmail } from "../api/gmail";
import { COLUNAS } from "./cartao";

// Gmail do escritório (spec 067): a IA lê as movimentações que chegam nele, como no Outlook
export function CartaoGmail() {
  const gmail = useGmail();
  const conectar = useConectarGmail();
  const desconectar = useDesconectarGmail();
  const d = gmail.data;
  const situacao =
    d === undefined
      ? gmail.isError
        ? "Não foi possível ler"
        : "Lendo…"
      : !d.configurada
        ? "Não configurado neste servidor"
        : !d.conectada
          ? "Não conectado"
          : d.erro !== undefined
            ? "Caiu: conecte de novo"
            : "Conectado";
  return (
    <section aria-label="Gmail" className="py-4">
      <div className={COLUNAS}>
        <h2 className="font-semibold">Gmail</h2>
        <p className="text-sm">{d?.endereco ?? "—"}</p>
        <p
          className={`text-sm ${d?.erro !== undefined ? "text-atencao" : "text-muted-foreground"}`}
        >
          {situacao}
        </p>
        <span />
        <div className="mt-2 flex gap-2 md:mt-0 md:justify-self-end">
          {d?.configurada === true &&
            (!d.conectada || d.erro !== undefined) && (
              <Button
                disabled={conectar.isPending}
                onClick={() => conectar.mutate()}
              >
                {d.conectada ? "Reconectar" : "Conectar com o Google"}
              </Button>
            )}
          {d?.conectada === true && (
            <Button
              variante="contorno"
              disabled={desconectar.isPending}
              onClick={() => desconectar.mutate()}
            >
              Desconectar
            </Button>
          )}
        </div>
      </div>
      {conectar.isError && (
        <p role="alert" className="mt-2 text-sm text-atencao">
          Não foi possível abrir o Google.
        </p>
      )}
    </section>
  );
}
