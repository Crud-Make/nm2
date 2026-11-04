import { Button } from "@/ui/button";

import { useDecidirCandidato } from "../api/candidatos";
import { dataPorExtenso } from "../formatacao";
import { mensagemDaDecisao } from "../mensagens";
import { STATUS, type CandidatoDetalhe } from "../rotulos";

export function DecisaoDoCandidato({
  candidato,
  admin,
}: {
  candidato: CandidatoDetalhe;
  admin: boolean;
}) {
  if (!admin) return null;
  if (candidato.status === "aprovado" || candidato.status === "rejeitado") {
    const quando =
      candidato.decididoEm === undefined ? "" : ` em ${dataPorExtenso(candidato.decididoEm)}`;
    return (
      <p className="text-sm">
        {STATUS[candidato.status]}
        {quando}
      </p>
    );
  }
  return <Botoes id={candidato.id} />;
}

function Botoes({ id }: { id: string }) {
  const decidir = useDecidirCandidato(id);
  return (
    <div className="flex flex-wrap gap-2 border-t pt-4">
      <Button disabled={decidir.isPending} onClick={() => decidir.mutate("aprovado")}>
        Aprovar candidato
      </Button>
      <Button
        variante="contorno"
        disabled={decidir.isPending}
        onClick={() => decidir.mutate("rejeitado")}
      >
        Rejeitar candidato
      </Button>
      {decidir.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          {mensagemDaDecisao(decidir.error)}
        </p>
      )}
    </div>
  );
}
