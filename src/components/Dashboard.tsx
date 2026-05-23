import { Plus, Brain, Camera, Crown, Flame, Calendar, Zap, Moon, Sun } from 'lucide-react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Badge } from './ui/badge';
import { UserData, Deck } from '../App';
import { DeckCard } from './DeckCard';

interface DashboardProps {
  userData: UserData;
  onCreateDeck: () => void;
  onEditDeck: (deck: Deck) => void;
  onStudyDeck: (deck: Deck) => void;
  onQuickStudy: () => void;
  onDeleteDeck: (deckId: string) => void;
  onAIImport: () => void;
  onShowPaywall: () => void;
  onToggleTheme: () => void;
}

export function Dashboard({
  userData,
  onCreateDeck,
  onEditDeck,
  onStudyDeck,
  onQuickStudy,
  onDeleteDeck,
  onAIImport,
  onShowPaywall,
  onToggleTheme,
}: DashboardProps) {
  const today = new Date();
  const dueCards = userData.decks.reduce((total, deck) => {
    return total + deck.cards.filter((card) => new Date(card.nextReview) <= today).length;
  }, 0);

  const totalCards = userData.decks.reduce((total, deck) => total + deck.cards.length, 0);

  return (
    <div className="min-h-screen pb-24">
      {/* Header */}
      <div className="bg-gradient-to-r from-purple-600 to-blue-600 dark:from-purple-900 dark:to-blue-900 text-white p-6 rounded-b-3xl shadow-lg">
        <div className="flex justify-between items-start mb-6">
          <div>
            <h1 className="mb-2 text-white">SigmaCards</h1>
            <p className="text-purple-100 dark:text-purple-200">Keep learning every day</p>
          </div>
          <div className="flex gap-2">
            <Button
              onClick={onToggleTheme}
              variant="outline"
              size="sm"
              className="bg-white/20 border-white/30 text-white hover:bg-white/30"
            >
              {userData.theme === 'dark' ? (
                <Sun className="w-4 h-4" />
              ) : (
                <Moon className="w-4 h-4" />
              )}
            </Button>
            <Button
              onClick={onShowPaywall}
              variant="outline"
              size="sm"
              className="bg-white/20 border-white/30 text-white hover:bg-white/30"
            >
              {userData.isPremium ? (
                <>
                  <Crown className="w-4 h-4 mr-1 text-yellow-300" />
                  Premium
                </>
              ) : (
                'Upgrade'
              )}
            </Button>
          </div>
        </div>

        {/* Stats */}
        <div className="grid grid-cols-3 gap-3">
          <Card className="bg-white/10 backdrop-blur border-white/20 p-4">
            <Flame className="w-5 h-5 text-orange-300 mb-2" />
            <div className="text-white">{userData.studyStreak}</div>
            <div className="text-xs text-purple-100 dark:text-purple-200">Day Streak</div>
          </Card>
          <Card className="bg-white/10 backdrop-blur border-white/20 p-4">
            <Calendar className="w-5 h-5 text-blue-300 mb-2" />
            <div className="text-white">{dueCards}</div>
            <div className="text-xs text-purple-100 dark:text-purple-200">Due Today</div>
          </Card>
          <Card className="bg-white/10 backdrop-blur border-white/20 p-4">
            <Brain className="w-5 h-5 text-pink-300 mb-2" />
            <div className="text-white">{userData.decks.length}</div>
            <div className="text-xs text-purple-100 dark:text-purple-200">Decks</div>
          </Card>
        </div>
      </div>

      {/* Quick Study Button */}
      {totalCards > 0 && (
        <div className="px-6 pt-6">
          <Button
            onClick={onQuickStudy}
            className="w-full h-auto py-6 bg-gradient-to-r from-purple-600 via-blue-600 to-pink-600 hover:from-purple-700 hover:via-blue-700 hover:to-pink-700 dark:from-purple-700 dark:via-blue-700 dark:to-pink-700 dark:hover:from-purple-800 dark:hover:via-blue-800 dark:hover:to-pink-800 shadow-lg"
            size="lg"
          >
            <div className="flex items-center gap-3">
              <Zap className="w-6 h-6" />
              <div className="text-left">
                <div className="text-white">Start Learning</div>
                <div className="text-sm text-purple-100 dark:text-purple-200">
                  {dueCards > 0 ? `${dueCards} cards ready` : 'Review all cards'}
                </div>
              </div>
            </div>
          </Button>
        </div>
      )}

      {/* Quick Actions */}
      <div className="p-6 space-y-4">
        <h2 className="text-gray-900 dark:text-gray-100">Quick Actions</h2>
        <div className="grid grid-cols-2 gap-3">
          <Button
            onClick={onCreateDeck}
            className="h-auto py-4 flex flex-col items-center gap-2 bg-purple-600 hover:bg-purple-700 dark:bg-purple-700 dark:hover:bg-purple-800"
          >
            <Plus className="w-6 h-6" />
            <span>Create Deck</span>
          </Button>
          <Button
            onClick={onAIImport}
            className="h-auto py-4 flex flex-col items-center gap-2 bg-gradient-to-r from-pink-600 to-purple-600 hover:from-pink-700 hover:to-purple-700 dark:from-pink-700 dark:to-purple-700 dark:hover:from-pink-800 dark:hover:to-purple-800"
          >
            <Camera className="w-6 h-6" />
            <span>AI Import</span>
            {!userData.isPremium && (
              <Badge className="bg-yellow-400 text-yellow-900 text-xs">Premium</Badge>
            )}
          </Button>
        </div>
      </div>

      {/* Decks */}
      <div className="px-6 pb-6">
        <h2 className="mb-4 text-gray-900 dark:text-gray-100">Your Decks</h2>
        {userData.decks.length === 0 ? (
          <Card className="p-8 text-center dark:bg-gray-800 dark:border-gray-700">
            <Brain className="w-12 h-12 text-gray-400 dark:text-gray-500 mx-auto mb-3" />
            <h3 className="mb-2 text-gray-600 dark:text-gray-400">No decks yet</h3>
            <p className="text-gray-500 dark:text-gray-400 mb-4">Create your first deck to start learning</p>
            <Button onClick={onCreateDeck} size="sm">
              <Plus className="w-4 h-4 mr-2" />
              Create Deck
            </Button>
          </Card>
        ) : (
          <div className="space-y-3">
            {userData.decks.map((deck) => (
              <DeckCard
                key={deck.id}
                deck={deck}
                onEdit={() => onEditDeck(deck)}
                onStudy={() => onStudyDeck(deck)}
                onDelete={() => onDeleteDeck(deck.id)}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
