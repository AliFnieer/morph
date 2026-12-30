import { AboutSection } from "@/components/about-section";
import { AppShell } from "@/components/app-shell";
import { ConverterPanel } from "@/components/converter-panel";
import { Footer } from "@/components/footer";
import { FormatsExplorer } from "@/components/formats-explorer";
import { Hero } from "@/components/hero";
import { HistoryPanel } from "@/components/history-panel";
import { StatsGrid } from "@/components/stats-grid";

export default function HomePage() {
  return (
    <AppShell>
      <Hero />
      <StatsGrid />

      <div className="mt-14 space-y-16 lg:mt-16 lg:space-y-20">
        <ConverterPanel />
        <FormatsExplorer />
        <HistoryPanel />
        <AboutSection />
      </div>

      <Footer />
    </AppShell>
  );
}
