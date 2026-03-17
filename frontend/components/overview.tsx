import { Lightbulb, FileText, Eye } from "lucide-react";

interface FeatureNodeProps {
  icon: React.ReactNode;
  title: string;
  description: string;
}

function FeatureNode({ icon, title, description }: FeatureNodeProps) {
  return (
    <div className="flex flex-col items-center text-center group">
      {/* Icon circle */}
      <div className="w-16 h-16 md:w-20 md:h-20 rounded-full bg-primary-foreground/10 border-2 border-primary-foreground/20 flex items-center justify-center">
        {icon}
      </div>

      {/* Feature content */}
      <div className="mt-6 max-w-55 md:max-w-70">
        <h3 className="text-lg md:text-xl font-semibold text-primary-foreground mb-3">
          {title}
        </h3>
        <p className="text-sm md:text-base text-primary-foreground/70 leading-relaxed">
          {description}
        </p>
      </div>
    </div>
  );
}

export default function Overview() {
  const features = [
    {
      icon: <Lightbulb className="w-6 h-6 md:w-7 md:h-7 text-warning-400" />,
      title: "Brainstorm",
      description: "Generate ideas and collaborate with your team in real-time",
    },
    {
      icon: <FileText className="w-6 h-6 md:w-7 md:h-7 text-success-400" />,
      title: "Document",
      description: "Create and organize your project documentation effortlessly",
    },
    {
      icon: <Eye className="w-6 h-6 md:w-7 md:h-7 text-indigo-400" />,
      title: "Review",
      description: "Review and provide feedback on code and documents",
    },
  ];

  return (
    <section className="relative bg-primary rounded-[4rem] max-w-360 ml-auto mr-auto border-6 border-accent">
      {/* Content */}
      <div className="mx-auto max-w-7xl px-6 py-20 md:py-20">
        {/* Section header */}
        <div className="text-center mb-16 md:mb-20">
          <h2 className="text-3xl md:text-4xl lg:text-5xl font-semibold text-primary-foreground mb-5">
            What is C8
          </h2>
          <p className="text-sm md:text-base text-primary-foreground/80 max-w-2xl mx-auto leading-relaxed">
            C8 is a powerful developer platform designed to streamline collaboration and 
            communication. Build, share, and deploy your projects with tools built for 
            modern development workflows.
          </p>
          {/* <div className="mt-6 h-px w-24 bg-primary-foreground/20 mx-auto" /> */}
        </div>

        {/* Horizontal flow timeline */}
        <div className="relative">
          {/* Feature nodes */}
          <div className="flex items-center justify-center gap-8 md:gap-12 lg:gap-16">
            {features.map((feature, index) => (
              <FeatureNode
                key={index}
                icon={feature.icon}
                title={feature.title}
                description={feature.description}
              />
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}