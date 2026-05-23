import { X, Check, Crown, Zap, Brain, Camera, Sparkles, Star } from 'lucide-react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Badge } from './ui/badge';
import { motion } from 'motion/react';
import { toast } from 'sonner@2.0.3';

interface PaywallScreenProps {
  onUpgrade: () => void;
  onClose: () => void;
}

const features = [
  {
    icon: Camera,
    title: 'AI-Powered Card Creation',
    description: 'Generate flashcards from PDFs and photos instantly',
  },
  {
    icon: Sparkles,
    title: 'Unlimited Decks & Cards',
    description: 'Create as many decks and flashcards as you need',
  },
  {
    icon: Brain,
    title: 'Advanced Analytics',
    description: 'Track your learning progress with detailed insights',
  },
  {
    icon: Zap,
    title: 'Priority Support',
    description: 'Get help when you need it with premium support',
  },
];

export function PaywallScreen({ onUpgrade, onClose }: PaywallScreenProps) {
  const handleUpgrade = () => {
    // In a real app, this would integrate with payment processing
    toast.success('Welcome to Premium! 🎉');
    onUpgrade();
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-purple-600 via-blue-600 to-pink-600 relative overflow-hidden">
      {/* Animated background elements */}
      <div className="absolute inset-0 overflow-hidden">
        <motion.div
          animate={{
            scale: [1, 1.2, 1],
            rotate: [0, 90, 0],
          }}
          transition={{
            duration: 20,
            repeat: Infinity,
            ease: 'linear',
          }}
          className="absolute -top-1/4 -right-1/4 w-96 h-96 bg-white/10 rounded-full blur-3xl"
        />
        <motion.div
          animate={{
            scale: [1, 1.3, 1],
            rotate: [0, -90, 0],
          }}
          transition={{
            duration: 15,
            repeat: Infinity,
            ease: 'linear',
          }}
          className="absolute -bottom-1/4 -left-1/4 w-96 h-96 bg-white/10 rounded-full blur-3xl"
        />
      </div>

      {/* Content */}
      <div className="relative min-h-screen flex flex-col">
        {/* Close button */}
        <div className="p-4 flex justify-end">
          <Button
            onClick={onClose}
            variant="ghost"
            size="sm"
            className="text-white hover:bg-white/20"
          >
            <X className="w-5 h-5" />
          </Button>
        </div>

        {/* Header */}
        <div className="flex-1 px-6 pb-6 flex flex-col">
          <div className="text-center mb-8">
            <motion.div
              initial={{ scale: 0 }}
              animate={{ scale: 1 }}
              transition={{ type: 'spring', duration: 0.6 }}
              className="inline-flex items-center justify-center w-20 h-20 bg-yellow-400 rounded-full mb-4"
            >
              <Crown className="w-10 h-10 text-yellow-900" />
            </motion.div>
            <h1 className="mb-3 text-white">Upgrade to Premium</h1>
            <p className="text-purple-100 max-w-sm mx-auto">
              Unlock the full power of AI-enhanced learning
            </p>
          </div>

          {/* Features */}
          <div className="space-y-3 mb-8">
            {features.map((feature, index) => {
              const Icon = feature.icon;
              return (
                <motion.div
                  key={index}
                  initial={{ opacity: 0, x: -20 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ delay: index * 0.1 }}
                >
                  <Card className="p-4 bg-white/10 backdrop-blur border-white/20">
                    <div className="flex items-start gap-3">
                      <div className="w-10 h-10 rounded-full bg-white/20 flex items-center justify-center flex-shrink-0">
                        <Icon className="w-5 h-5 text-white" />
                      </div>
                      <div>
                        <h3 className="text-white mb-1">{feature.title}</h3>
                        <p className="text-purple-100 text-sm">{feature.description}</p>
                      </div>
                      <Check className="w-5 h-5 text-green-300 flex-shrink-0" />
                    </div>
                  </Card>
                </motion.div>
              );
            })}
          </div>

          {/* Pricing */}
          <div className="mt-auto">
            <Card className="p-6 bg-white mb-4">
              <div className="flex items-center justify-between mb-4">
                <div>
                  <div className="flex items-center gap-2 mb-1">
                    <h2 className="text-gray-900">Premium Plan</h2>
                    <Badge className="bg-yellow-400 text-yellow-900">
                      <Star className="w-3 h-3 mr-1" />
                      Popular
                    </Badge>
                  </div>
                  <p className="text-gray-600">Unlimited access to all features</p>
                </div>
                <div className="text-right">
                  <div className="text-gray-900">
                    <span className="text-3xl">$9.99</span>
                  </div>
                  <div className="text-gray-500 text-sm">/month</div>
                </div>
              </div>

              <Button
                onClick={handleUpgrade}
                className="w-full bg-gradient-to-r from-purple-600 to-pink-600 hover:from-purple-700 hover:to-pink-700"
                size="lg"
              >
                Start 7-Day Free Trial
              </Button>

              <p className="text-center text-xs text-gray-500 mt-3">
                Cancel anytime. No commitment required.
              </p>
            </Card>

            <p className="text-center text-xs text-purple-100">
              By continuing, you agree to our Terms of Service and Privacy Policy
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
