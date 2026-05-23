import { useState } from 'react';
import { Brain, Zap, Camera, ArrowRight } from 'lucide-react';
import { Button } from './ui/button';
import { motion, AnimatePresence } from 'motion/react';

interface OnboardingFlowProps {
  onComplete: () => void;
}

const onboardingSteps = [
  {
    icon: Brain,
    title: 'Welcome to SigmaCards',
    description: 'Master any subject with AI-powered flashcards and spaced repetition',
    color: 'text-purple-600',
    bgColor: 'bg-purple-100',
  },
  {
    icon: Zap,
    title: 'Learn Smarter, Not Harder',
    description: 'Our spaced repetition algorithm shows you cards at the perfect time for maximum retention',
    color: 'text-blue-600',
    bgColor: 'bg-blue-100',
  },
  {
    icon: Camera,
    title: 'Create Cards with AI',
    description: 'Take a photo of your notes or upload a PDF, and let AI generate flashcards instantly',
    color: 'text-pink-600',
    bgColor: 'bg-pink-100',
  },
];

export function OnboardingFlow({ onComplete }: OnboardingFlowProps) {
  const [currentStep, setCurrentStep] = useState(0);

  const handleNext = () => {
    if (currentStep < onboardingSteps.length - 1) {
      setCurrentStep(currentStep + 1);
    } else {
      onComplete();
    }
  };

  const handleSkip = () => {
    onComplete();
  };

  const step = onboardingSteps[currentStep];
  const Icon = step.icon;

  return (
    <div className="min-h-screen flex flex-col items-center justify-between p-6 pt-16 pb-8">
      <button
        onClick={handleSkip}
        className="self-end text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 transition-colors"
      >
        Skip
      </button>

      <AnimatePresence mode="wait">
        <motion.div
          key={currentStep}
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0, y: -20 }}
          transition={{ duration: 0.3 }}
          className="flex-1 flex flex-col items-center justify-center text-center max-w-sm"
        >
          <div className={`${step.bgColor} dark:bg-opacity-20 rounded-full p-8 mb-8`}>
            <Icon className={`w-16 h-16 ${step.color} dark:opacity-90`} />
          </div>

          <h1 className="mb-4 text-gray-900 dark:text-gray-100">{step.title}</h1>
          <p className="text-gray-600 dark:text-gray-400">{step.description}</p>
        </motion.div>
      </AnimatePresence>

      <div className="w-full max-w-sm space-y-4">
        {/* Progress dots */}
        <div className="flex justify-center gap-2 mb-6">
          {onboardingSteps.map((_, index) => (
            <div
              key={index}
              className={`h-2 rounded-full transition-all ${
                index === currentStep
                  ? 'w-8 bg-purple-600 dark:bg-purple-500'
                  : 'w-2 bg-gray-300 dark:bg-gray-600'
              }`}
            />
          ))}
        </div>

        <Button onClick={handleNext} className="w-full bg-purple-600 hover:bg-purple-700 dark:bg-purple-700 dark:hover:bg-purple-800">
          {currentStep < onboardingSteps.length - 1 ? (
            <>
              Next <ArrowRight className="ml-2 w-4 h-4" />
            </>
          ) : (
            'Get Started'
          )}
        </Button>
      </div>
    </div>
  );
}
