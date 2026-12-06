import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { useAccount } from "wagmi";
import { useTranslation } from "react-i18next";
import { Globe } from "lucide-react";
import { ConnectButton } from "@/components/wallet/ConnectButton";
import { RegisterSheet } from "@/components/wallet/RegisterSheet";
import { LanguageToggle } from "@/components/shared/LanguageToggle";
import { useUser } from "@/hooks/useUser";

export default function Landing() {
  const { t, i18n } = useTranslation();
  const navigate = useNavigate();
  const { address, isConnected } = useAccount();
  const { data: user, isLoading } = useUser(address);
  const [showRegister, setShowRegister] = useState(false);

  useEffect(() => {
    if (!isConnected || isLoading) return;
    if (user) {
      navigate("/dashboard", { replace: true });
    } else if (isConnected && !user) {
      setShowRegister(true);
    }
  }, [isConnected, user, isLoading, navigate]);

  return (
    <div className="min-h-screen bg-surface text-text-primary flex flex-col max-w-mobile mx-auto">
      <div className="px-5 py-4 flex justify-between items-center">
        <span className="font-display text-lg font-extrabold text-brand-gold">
          LinkWorld
        </span>
        <div className="flex items-center gap-3">
          <LanguageToggle />
          <ConnectButton />
        </div>
      </div>

      <div className="flex-1 flex flex-col items-center justify-center px-6 text-center">
        <div className="w-[72px] h-[72px] rounded-full bg-gradient-hero flex items-center justify-center mb-7 ring-1 ring-brand-gold/40">
          <Globe className="size-9 text-brand-gold" strokeWidth={1.5} />
        </div>
        <h1 className="text-[32px] font-extrabold leading-tight mb-3">
          {t("landing.title")}<br />{t("landing.titleLine2")}
        </h1>
        <p className="text-sm text-text-secondary leading-relaxed mb-9">
          {t("landing.subtitle")}
        </p>
        <ConnectButton label={t("common.getStarted")} />
        <button onClick={() => navigate("/roamzy")} className="mt-3 text-sm text-text-secondary border border-border rounded-xl px-12 py-3 w-full max-w-[280px]">
          {i18n.language.toLowerCase().startsWith("zh") ? "查看 Roamzy 实时资费" : "Explore Roamzy live rates"}
        </button>
      </div>

      <div className="text-center py-6 px-6 border-t border-border text-sm text-text-secondary leading-relaxed">
        {t("landing.valueProposition")}
      </div>

      {address && (
        <RegisterSheet
          address={address}
          open={showRegister}
          onClose={() => setShowRegister(false)}
          onSuccess={() => navigate("/dashboard", { replace: true })}
        />
      )}
    </div>
  );
}
