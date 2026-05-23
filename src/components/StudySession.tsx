import { useState, useEffect } from 'react';
import { ArrowLeft, RotateCw, CheckCircle } from 'lucide-react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Progress } from './ui/progress';
import { Deck, Flashcard } from '../App';
import { motion } from 'motion/react';
import { toast } from 'sonner@2.0.3';

interface StudySessionProps {
  deck: Deck;
  onComplete: (updatedDeck: Deck) => void;
  onBack: () => void;
}

type Difficulty = 'again' | 'hard' | 'good' | 'easy';

export function StudySession({ deck, onComplete, onBack }: StudySessionProps) {
  const [currentCardIndex, setCurrentCardIndex] = useState(0);
  const [isFlipped, setIsFlipped] = useState(false);
  const [studyCards, setStudyCards] = useState<Flashcard[]>([]);
  const [completedCards, setCompletedCards] = useState(0);

  useEffect(() => {
    // Get cards that are due for review
    const today = new Date();
    const due = deck.cards.filter((card) => new Date(card.nextReview) <= today);
    if (due.length > 0) {
      setStudyCards(due);
    } else {
      // If no cards are due, study all cards
      setStudyCards([...deck.cards]);
    }
  }, [deck]);

  const currentCard = studyCards[currentCardIndex];

  const calculateNextReview = (card: Flashcard, difficulty: Difficulty) => {
    let newInterval = card.interval;
    let newEaseFactor = card.easeFactor;
    let newRepetitions = card.repetitions;

    switch (difficulty) {
      case 'again':
        newInterval = 1;
        newRepetitions = 0;
        newEaseFactor = Math.max(1.3, card.easeFactor - 0.2);
        break;
      case 'hard':
        newInterval = Math.max(1, Math.round(card.interval * 1.2));
        newEaseFactor = Math.max(1.3, card.easeFactor - 0.15);
        newRepetitions = card.repetitions + 1;
        break;
      case 'good':
        if (card.repetitions === 0) {
          newInterval = 1;
        } else if (card.repetitions === 1) {
          newInterval = 6;
        } else {
          newInterval = Math.round(card.interval * card.easeFactor);
        }
        newRepetitions = card.repetitions + 1;
        break;
      case 'easy':
        if (card.repetitions === 0) {
          newInterval = 4;
        } else {
          newInterval = Math.round(card.interval * card.easeFactor * 1.3);
        }
        newEaseFactor = card.easeFactor + 0.15;
        newRepetitions = card.repetitions + 1;
        break;
    }

    const nextReview = new Date();
    nextReview.setDate(nextReview.getDate() + newInterval);

    return {
      ...card,
      interval: newInterval,
      easeFactor: newEaseFactor,
      repetitions: newRepetitions,
      nextReview,
    };
  };

  const handleDifficulty = (difficulty: Difficulty) => {
    if (!currentCard) return;

    const updatedCard = calculateNextReview(currentCard, difficulty);
    const updatedCards = deck.cards.map((c) =>
      c.id === currentCard.id ? updatedCard : c
    );

    const updatedDeck = { ...deck, cards: updatedCards };

    if (currentCardIndex < studyCards.length - 1) {
      setCurrentCardIndex(currentCardIndex + 1);
      setIsFlipped(false);
      setCompletedCards(completedCards + 1);
    } else {
      // Session complete
      setCompletedCards(completedCards + 1);
      toast.success(`Study session complete! Reviewed ${studyCards.length} cards.`);
      setTimeout(() => onComplete(updatedDeck), 1500);
    }
  };

  const handleFlip = () => {
    setIsFlipped(!isFlipped);
  };

  if (!currentCard) {
    return (
      <div className="min-h-screen flex items-center justify-center p-6">
        <Card className="p-8 text-center max-w-sm w-full">
          <CheckCircle className="w-16 h-16 text-green-500 mx-auto mb-4" />
          <h2 className="mb-2 text-gray-900">All caught up!</h2>
          <p className="text-gray-600 mb-6">No cards are due for review right now.</p>
          <Button onClick={onBack} className="w-full">
            Back to Dashboard
          </Button>
        </Card>
      </div>
    );
  }

  const progress = (completedCards / studyCards.length) * 100;

  return (
    <div className="min-h-screen bg-gradient-to-br from-purple-50 via-blue-50 to-pink-50 pb-6">
      {/* Header */}
      <div className="bg-white border-b border-gray-200 px-4 py-4">
        <div className="flex items-center gap-3 mb-3">
          <Button variant="ghost" size="sm" onClick={onBack}>
            <ArrowLeft className="w-5 h-5" />
          </Button>
          <div className="flex-1">
            <h1 className="text-gray-900">{deck.name}</h1>
            <p className="text-sm text-gray-600">
              {completedCards} / {studyCards.length} cards
            </p>
          </div>
        </div>
        <Progress value={progress} className="h-2" />
      </div>

      {/* Card */}
      <div className="p-6 flex flex-col items-center justify-center min-h-[calc(100vh-200px)]">
        <motion.div
          key={currentCard.id}
          initial={{ scale: 0.9, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          className="w-full max-w-md"
        >
          <div
            onClick={handleFlip}
            className="relative w-full h-80 cursor-pointer"
            style={{ perspective: '1000px' }}
          >
            <motion.div
              animate={{ rotateY: isFlipped ? 180 : 0 }}
              transition={{ duration: 0.6 }}
              className="relative w-full h-full"
              style={{ transformStyle: 'preserve-3d' }}
            >
              {/* Front */}
              <Card
                className="absolute inset-0 p-8 flex flex-col items-center justify-center text-center bg-white shadow-xl"
                style={{ backfaceVisibility: 'hidden' }}
              >
                <div className="text-sm text-purple-600 mb-4">Question</div>
                {currentCard.image && (
                  <img
                    src={currentCard.image}
                    alt="Card"
                    className="w-full max-h-32 object-cover rounded-lg mb-4"
                  />
                )}
                <p className="text-gray-900">{currentCard.front}</p>
                <div className="absolute bottom-6 text-sm text-gray-400">
                  Tap to reveal
                </div>
              </Card>

              {/* Back */}
              <Card
                className="absolute inset-0 p-8 flex flex-col items-center justify-center text-center bg-gradient-to-br from-purple-600 to-blue-600 text-white shadow-xl"
                style={{
                  backfaceVisibility: 'hidden',
                  transform: 'rotateY(180deg)',
                }}
              >
                <div className="text-sm text-purple-200 mb-4">Answer</div>
                {currentCard.image && (
                  <img
                    src={currentCard.image}
                    alt="Card"
                    className="w-full max-h-32 object-cover rounded-lg mb-4 opacity-90"
                  />
                )}
                <p className="text-white">{currentCard.back}</p>
              </Card>
            </motion.div>
          </div>
        </motion.div>

        {/* Difficulty Buttons */}
        {isFlipped && (
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            className="w-full max-w-md mt-8 space-y-3"
          >
            <p className="text-center text-gray-600 mb-4">How well did you know this?</p>
            <div className="grid grid-cols-2 gap-3">
              <Button
                onClick={() => handleDifficulty('again')}
                variant="outline"
                className="border-red-300 text-red-700 hover:bg-red-50"
              >
                <RotateCw className="w-4 h-4 mr-2" />
                Again
              </Button>
              <Button
                onClick={() => handleDifficulty('hard')}
                variant="outline"
                className="border-orange-300 text-orange-700 hover:bg-orange-50"
              >
                Hard
              </Button>
              <Button
                onClick={() => handleDifficulty('good')}
                className="bg-blue-600 hover:bg-blue-700"
              >
                Good
              </Button>
              <Button
                onClick={() => handleDifficulty('easy')}
                className="bg-green-600 hover:bg-green-700"
              >
                Easy
              </Button>
            </div>
          </motion.div>
        )}
      </div>
    </div>
  );
}
