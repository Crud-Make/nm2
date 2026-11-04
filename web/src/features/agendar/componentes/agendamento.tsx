import { useState } from "react";

import { erroDoLink, useReservar, type Horario, type Link } from "../api/agendar";
import { AtendimentoMarcado, LinkIndisponivel } from "./avisos-do-link";
import { EscolhaDeHorario } from "./escolha-de-horario";
import { EscolhaDeModalidade } from "./escolha-de-modalidade";

// dia e hora numa tela, modalidade na seguinte, depois o resultado
export function Agendamento({ token, link }: { token: string; link: Link }) {
  const reservar = useReservar(token);
  const [escolhido, setEscolhido] = useState<Horario | null>(null);

  if (reservar.isSuccess) {
    return <AtendimentoMarcado {...reservar.data} endereco={link.endereco} />;
  }
  const erro = reservar.isError ? erroDoLink(reservar.error) : null;
  if (erro === "ja_usado" || erro === "expirado" || erro === "link_invalido") {
    return <LinkIndisponivel erro={erro} />;
  }

  return (
    <>
      <h1 className="mb-1 text-2xl font-semibold">Olá, {link.primeiroNome}</h1>
      <p className="mb-6 text-base text-muted-foreground">
        Escolha o melhor dia e horário para o seu atendimento.
      </p>
      {escolhido ? (
        <EscolhaDeModalidade
          quando={escolhido.rotulo}
          endereco={link.endereco}
          marcando={reservar.isPending}
          aoVoltar={() => setEscolhido(null)}
          aoConfirmar={(modalidade) =>
            reservar.mutate(
              { inicio: escolhido.inicio, modalidade },
              { onError: (e) => erroDoLink(e) === "horario_ocupado" && setEscolhido(null) },
            )
          }
        />
      ) : (
        <Horarios horarios={link.horarios} aoEscolher={setEscolhido} />
      )}
      {erro && <AvisoDaReserva erro={erro} />}
      <p className="mt-8 text-sm text-muted-foreground">{link.nomeEscritorio}</p>
    </>
  );
}

function Horarios({
  horarios,
  aoEscolher,
}: {
  horarios: Horario[];
  aoEscolher: (h: Horario) => void;
}) {
  if (horarios.length === 0) {
    return (
      <p className="text-base">
        Nossa agenda está cheia nos próximos dias. Responda no WhatsApp que a equipe encaixa você no
        primeiro horário que abrir.
      </p>
    );
  }
  return <EscolhaDeHorario horarios={horarios} aoEscolher={aoEscolher} />;
}

function AvisoDaReserva({ erro }: { erro: string }) {
  return (
    <p role="alert" className="mt-4 text-base text-atencao">
      {erro === "horario_ocupado"
        ? "Esse horário acabou de ser marcado por outra pessoa. Escolha outro, por favor."
        : "Não consegui marcar agora. Verifique sua internet e tente de novo."}
    </p>
  );
}
