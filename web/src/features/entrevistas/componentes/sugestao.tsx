import { Button } from "@/ui/button";

import { useDecidirAssinatura } from "../api/candidatos";
import { dataPorExtenso, nomesDiferem, simNao } from "../formatacao";
import { mensagemDaDecisao } from "../mensagens";
import { ASSINATURA, type AnaliseAssinatura, type CandidatoDetalhe } from "../rotulos";
import { Linha } from "./linha";

export function Sugestao({ candidato }: { candidato: CandidatoDetalhe }) {
  const analise = candidato.analise;
  const foto = candidato.fotoEnviada === true;
  return (
    <section className="space-y-3 border-t pt-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-sm font-semibold">Assinatura</h3>
        <span className="text-sm">{ASSINATURA[candidato.assinatura]}</span>
      </div>
      <Aviso analise={analise} foto={foto} />
      {candidato.fotoUrl !== undefined && (
        <img
          src={candidato.fotoUrl}
          alt="Foto do nome e da assinatura"
          className="h-40 w-full rounded-lg object-cover"
        />
      )}
      {analise?.situacao === "pronta" && <Campos analise={analise} nome={candidato.nome} />}
      {candidato.linkExpiraEm !== undefined && candidato.assinatura === "pendente" && (
        <p className="text-xs text-muted-foreground">
          Link válido até {dataPorExtenso(candidato.linkExpiraEm)}
        </p>
      )}
      <Botoes id={candidato.id} assinatura={candidato.assinatura} foto={foto} />
    </section>
  );
}

function Aviso({ analise, foto }: { analise: AnaliseAssinatura | undefined; foto: boolean }) {
  if (!foto) {
    return (
      <p className="text-sm text-muted-foreground">Ainda não há foto do nome e da assinatura.</p>
    );
  }
  if (analise === undefined || analise.situacao === "pendente") {
    return (
      <p className="text-sm text-muted-foreground">
        Foto recebida. A análise ainda não ficou pronta.
      </p>
    );
  }
  if (analise.situacao === "nao_analisada") {
    return (
      <p role="status" className="text-sm text-destructive">
        A análise não foi feita. {analise.observacoes ?? "Confira a assinatura a olho."}
      </p>
    );
  }
  if (analise.situacao === "falhou") {
    return (
      <p role="status" className="text-sm text-destructive">
        A análise falhou. A foto continua guardada; a equipe decide mesmo assim.
      </p>
    );
  }
  return (
    <p className="text-sm text-muted-foreground">
      Sugestão da análise. Aceitar ou recusar é decisão da equipe.
    </p>
  );
}

function Campos({ analise, nome }: { analise: AnaliseAssinatura; nome: string }) {
  const lido = analise.nomeLegivel === false ? "Ilegível" : analise.nomeExtraido;
  return (
    <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
      <Linha termo="Nome cadastrado" valor={nome} />
      {lido !== undefined && lido !== "" && <Linha termo="Nome lido na foto" valor={lido} />}
      {nomesDiferem(nome, analise.nomeExtraido) && (
        <p className="col-span-2 text-muted-foreground">
          Os nomes diferem. O cadastro não muda sozinho.
        </p>
      )}
      <Linha termo="Assinatura presente" valor={simNao(analise.assinaturaPresente)} />
      <Linha termo="Assinatura autêntica" valor={simNao(analise.assinaturaAutentica)} />
      {analise.confianca !== undefined && (
        <Linha termo="Confiança" valor={`${analise.confianca}%`} />
      )}
      {analise.qualidadeImagem !== undefined && (
        <Linha termo="Qualidade" valor={analise.qualidadeImagem} />
      )}
      {analise.observacoes !== undefined && (
        <Linha termo="Observações" valor={analise.observacoes} />
      )}
    </dl>
  );
}

function Botoes(p: { id: string; assinatura: CandidatoDetalhe["assinatura"]; foto: boolean }) {
  const decidir = useDecidirAssinatura(p.id);
  if (p.assinatura !== "pendente" || !p.foto) return null;
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button disabled={decidir.isPending} onClick={() => decidir.mutate("aceita")}>
        Aceitar assinatura
      </Button>
      <Button
        variante="contorno"
        disabled={decidir.isPending}
        onClick={() => decidir.mutate("recusada")}
      >
        Recusar assinatura
      </Button>
      {decidir.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          {mensagemDaDecisao(decidir.error)}
        </p>
      )}
    </div>
  );
}
