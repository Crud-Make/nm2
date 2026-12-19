import type { PastaDaCarteira } from "../api/clientes";

// o status diz onde a pasta está; isto diz o que fazer, só com documentação completa (NM ONE
// ControladoriaPage.tsx:62-69, cenários 7 e 39). Sem barema não conta como completa.
export function providenciaDaLinha(
  pasta: Pick<PastaDaCarteira, "status" | "barema">,
) {
  if (pasta.barema.percentual !== 100) return null;
  if (pasta.status === "em_andamento") return "Iniciar Produção Jurídica";
  if (pasta.status === "pronto_para_protocolo") return "Protocolar";
  return null;
}

export function ProximaProvidencia({ pasta }: { pasta: PastaDaCarteira }) {
  const acao = providenciaDaLinha(pasta);
  if (acao === null) return null;
  return (
    <span className="hidden shrink-0 text-[11px] font-medium text-primary xl:block">
      {acao}
    </span>
  );
}
