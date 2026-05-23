import { Play, Trash2, BookOpen, Pencil } from 'lucide-react';
import { Card } from './ui/card';
import { Button } from './ui/button';
import { Deck } from '../App';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from './ui/alert-dialog';

interface DeckCardProps {
  deck: Deck;
  onEdit: () => void;
  onStudy: () => void;
  onDelete: () => void;
}

export function DeckCard({ deck, onEdit, onStudy, onDelete }: DeckCardProps) {
  const today = new Date();
  const dueCards = deck.cards.filter((card) => new Date(card.nextReview) <= today).length;

  return (
    <Card className="p-4 hover:shadow-md transition-shadow dark:bg-gray-800 dark:border-gray-700">
      <div className="flex items-start gap-3">
        <div
          className={`w-12 h-12 rounded-xl ${deck.color} flex items-center justify-center flex-shrink-0`}
        >
          <BookOpen className="w-6 h-6 text-white" />
        </div>
        <div className="flex-1 min-w-0">
          <h3 className="text-gray-900 dark:text-gray-100 mb-1 truncate">{deck.name}</h3>
          <p className="text-gray-500 dark:text-gray-400 text-sm mb-2 line-clamp-1">{deck.description}</p>
          <div className="flex items-center gap-4 text-sm text-gray-600 dark:text-gray-400">
            <span>{deck.cards.length} cards</span>
            {dueCards > 0 && (
              <span className="text-purple-600 dark:text-purple-400">{dueCards} due</span>
            )}
          </div>
        </div>
        <div className="flex flex-col gap-2">
          <Button
            onClick={onEdit}
            size="sm"
            variant="outline"
            className="hover:bg-gray-100 dark:hover:bg-gray-700"
          >
            <Pencil className="w-4 h-4" />
          </Button>
          <Button
            onClick={onStudy}
            size="sm"
            className="bg-purple-600 hover:bg-purple-700 dark:bg-purple-700 dark:hover:bg-purple-800"
            disabled={deck.cards.length === 0}
          >
            <Play className="w-4 h-4" />
          </Button>
          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button
                size="sm"
                variant="outline"
                className="text-red-600 hover:text-red-700 hover:bg-red-50 dark:text-red-400 dark:hover:text-red-300 dark:hover:bg-red-950"
              >
                <Trash2 className="w-4 h-4" />
              </Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Delete deck?</AlertDialogTitle>
                <AlertDialogDescription>
                  This will permanently delete "{deck.name}" and all its cards. This action cannot be undone.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Cancel</AlertDialogCancel>
                <AlertDialogAction
                  onClick={onDelete}
                  className="bg-red-600 hover:bg-red-700"
                >
                  Delete
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </div>
      </div>
    </Card>
  );
}
