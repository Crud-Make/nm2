import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useEnviarAoDrive } from "../../api/drive";
import { detalheDoErro } from "../../api/problema";

function avisoDoErro(erro: unknown): string {
  if (ehStatus(erro, 503)) return "O Google Drive não está configurado neste servidor.";
  if (ehStatus(erro, 409)) {
    const d = detalheDoErro(erro) ?? "";
    if (d.includes("drive"))
      return "Conecte o Google Drive em Documentos do processo › Do Google Drive.";
    return "A minuta não está pronta para sair.";
  }
  return "O Google Drive não respondeu. Tente de novo em instantes.";
}

// spec 066-I: minuta sigilosa (segredo de justiça, 019 item 15) só sai com confirmação explícita
export function EnviarAoDrive({
  minutaId,
  sigilosa,
  travado,
}: {
  minutaId: string;
  sigilosa: boolean;
  // texto não salvo: o Drive receberia a versão anterior
  travado: boolean;
}) {
  const enviar = useEnviarAoDrive(minutaId);
  const aoClicar = () => {
    if (
      sigilosa &&
      !window.confirm(
        "Esta minuta é sigilosa (segredo de justiça). Enviar mesmo assim ao seu Google Drive?",
      )
    )
      return;
    enviar.mutate(sigilosa);
  };
  return (
    <div className="flex flex-col items-end gap-1">
      <Button
        variante="contorno"
        className="h-8"
        disabled={travado || enviar.isPending}
        onClick={aoClicar}
      >
        {enviar.isPending ? "Enviando…" : "Enviar ao Drive"}
      </Button>
      {enviar.isSuccess && (
        <a href={enviar.data.link} target="_blank" rel="noreferrer" className="text-xs underline">
          Abrir no Drive
        </a>
      )}
      {enviar.isError && (
        <p role="alert" className="max-w-[280px] text-right text-xs text-destructive">
          {avisoDoErro(enviar.error)}
        </p>
      )}
    </div>
  );
}
