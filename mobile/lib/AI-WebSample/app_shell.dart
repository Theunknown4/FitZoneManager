import 'package:material_ui/material_ui.dart';
import 'package:fit_zone_manager/AI-WebSample/app_router.dart';
import 'package:fit_zone_manager/AI-WebSample/pages/dashboard_page.dart';
import 'package:fit_zone_manager/AI-WebSample/pages/profile.dart';
import 'package:fit_zone_manager/AI-WebSample/pages/workouts.dart';

class AppShell extends StatelessWidget {
  const AppShell({super.key, required this.selectedIndex});
  final int selectedIndex;
  static const _pages = [DashboardPage(), WorkoutsPage(), ProfilePage()];
  static const _routes = [AppRoute.home, AppRoute.workouts, AppRoute.profile];
  static const _titles = ['FitZone', 'Workouts', 'Profile'];

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text(_titles[selectedIndex])),
    body: _pages[selectedIndex],
    floatingActionButton: selectedIndex == 1
        ? FloatingActionButton.extended(
            onPressed: () =>
                Navigator.of(context).pushNamed(AppRoute.newWorkout.path),
            icon: const Icon(Icons.add),
            label: const Text('Log workout'),
          )
        : null,
    bottomNavigationBar: NavigationBar(
      selectedIndex: selectedIndex,
      onDestinationSelected: (index) {
        if (index != selectedIndex) {
          Navigator.of(context).pushReplacementNamed(_routes[index].path);
        }
      },
      destinations: const [
        NavigationDestination(
          icon: Icon(Icons.home_outlined),
          selectedIcon: Icon(Icons.home),
          label: 'Home',
        ),
        NavigationDestination(
          icon: Icon(Icons.fitness_center_outlined),
          selectedIcon: Icon(Icons.fitness_center),
          label: 'Workouts',
        ),
        NavigationDestination(
          icon: Icon(Icons.person_outline),
          selectedIcon: Icon(Icons.person),
          label: 'Profile',
        ),
      ],
    ),
  );
}
